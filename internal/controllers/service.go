package controllers

import (
	"io/fs"

	"fanfiction.moe/internal/health"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/siteinfo"
)

type (
	Service struct {
		SettingsService settings.Service
		HealthService   health.Service
		SiteInfoService siteinfo.Service
		StaticFS        fs.FS
		HTMLContent     string
	}
)

func (s *Service) GetAPIRoutes() []FSetupRoute {
	var all []FSetupRoute
	all = append(all, s.getAllAuthRoutes()...)
	return all
}

func (s *Service) GetPageRoutes() []FSetupRoute {
	var all []FSetupRoute
	all = append(all, s.getAllHealthRoutes()...)
	all = append(all, s.getAllRobotsRoutes()...)
	all = append(all, s.getAllSPARoutes()...)
	return all
}
