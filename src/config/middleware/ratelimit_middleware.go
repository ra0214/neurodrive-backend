package middleware

import (
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

var (
	GeneralRateLimiter *IPRateLimiter
	AuthRateLimiter    *IPRateLimiter
)

func init() {
	// Limite General: 60 peticiones por minuto, burst de 15
	GeneralRateLimiter = NewIPRateLimiter(60, 15)
	// Limite Estricto para Auth: 20 peticiones por minuto, burst de 5
	AuthRateLimiter = NewIPRateLimiter(20, 5)
}

// visitor mantiene el estado del limitador y la última vez que la IP fue vista
type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// IPRateLimiter encapsula el mapa de IPs y protege contra carreras (Race Conditions)
type IPRateLimiter struct {
	ips map[string]*visitor
	mu  *sync.Mutex
	r   rate.Limit
	b   int
}

// NewIPRateLimiter inicializa un limiter con auto-limpieza
func NewIPRateLimiter(reqPerMin int, burst int) *IPRateLimiter {
	limiter := &IPRateLimiter{
		ips: make(map[string]*visitor),
		mu:  &sync.Mutex{},
		r:   rate.Limit(float64(reqPerMin) / 60.0), // Conversión a peticiones por segundo
		b:   burst,
	}

	// Rutina de limpieza en background para prevenir Memory Leaks
	go limiter.cleanupVisitors()
	return limiter
}

// getVisitor retorna el limiter de una IP o crea uno nuevo de forma Thread-Safe
func (i *IPRateLimiter) getVisitor(ip string) *rate.Limiter {
	i.mu.Lock()
	defer i.mu.Unlock() // IMPORTANTE: Mantenemos el bloqueo durante lectura y escritura del mapa

	v, exists := i.ips[ip]
	if !exists {
		limiter := rate.NewLimiter(i.r, i.b)
		i.ips[ip] = &visitor{limiter, time.Now()}
		return limiter
	}

	v.lastSeen = time.Now()
	return v.limiter
}

func (i *IPRateLimiter) cleanupVisitors() {
	for {
		time.Sleep(time.Minute)
		i.mu.Lock()
		for ip, v := range i.ips {
			// Borramos de la memoria las IPs inactivas por más de 3 minutos
			if time.Since(v.lastSeen) > 3*time.Minute {
				delete(i.ips, ip)
			}
		}
		i.mu.Unlock()
	}
}

// LimitMiddleware retorna el middleware inyectable de Gin
func (i *IPRateLimiter) LimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		limiter := i.getVisitor(ip)

		if !limiter.Allow() {
			log.Printf("[SECURITY WARN] Rate limit excedido por IP: %s\n", ip)
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":   "Too Many Requests",
				"message": "Se ha excedido el límite de peticiones. Por favor, inténtelo de nuevo más tarde.",
			})
			return
		}
		c.Next()
	}
}
