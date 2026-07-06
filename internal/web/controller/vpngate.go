package controller

import (
	"net/http"
	"time"

	"github.com/mhsanaei/3x-ui/v3/internal/web/entity"
	"github.com/mhsanaei/3x-ui/v3/internal/web/service"

	"github.com/gin-gonic/gin"
)

// VPNGateController handles VPNGate node listing and latency-test endpoints.
type VPNGateController struct {
	BaseController
	vpnGateService service.VPNGateService
}

// NewVPNGateController creates and registers a VPNGateController under the given router group.
func NewVPNGateController(g *gin.RouterGroup) *VPNGateController {
	a := &VPNGateController{}
	a.initRouter(g)
	return a
}

func (a *VPNGateController) initRouter(g *gin.RouterGroup) {
	g.GET("/list", a.listServers)
	g.POST("/refresh", a.refreshServers)
}

// listServers returns the cached VPNGate server list (available servers only by default).
func (a *VPNGateController) listServers(c *gin.Context) {
	servers, err := a.vpnGateService.ListServers(false)
	if err != nil {
		c.JSON(http.StatusOK, entity.Msg{Success: false, Msg: err.Error()})
		return
	}
	fetchTime := a.vpnGateService.GetLastFetchTime()
	c.JSON(http.StatusOK, entity.Msg{
		Success: true,
		Obj: gin.H{
			"servers":       servers,
			"lastFetchTime": fetchTimeOrEmpty(fetchTime),
		},
	})
}

// refreshServers forces a fresh fetch from VPNGate, re-running connectivity checks.
func (a *VPNGateController) refreshServers(c *gin.Context) {
	servers, err := a.vpnGateService.ListServers(true)
	if err != nil {
		c.JSON(http.StatusOK, entity.Msg{Success: false, Msg: err.Error()})
		return
	}
	fetchTime := a.vpnGateService.GetLastFetchTime()
	c.JSON(http.StatusOK, entity.Msg{
		Success: true,
		Obj: gin.H{
			"servers":       servers,
			"lastFetchTime": fetchTimeOrEmpty(fetchTime),
		},
	})
}

func fetchTimeOrEmpty(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}
