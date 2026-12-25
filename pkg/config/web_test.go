package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConfigurationRequiresWebHostInProduction(t *testing.T) {
	conf, err := newConfiguration()
	require.NoError(t, err)
	conf.Base.RunEnv = ProdEnv
	conf.Web.Host = ""

	require.EqualError(t, conf.init(), "web.host is required in production")
}

func TestConfigurationAllowsEmptyWebHostInDevelopment(t *testing.T) {
	conf, err := newConfiguration()
	require.NoError(t, err)
	conf.Base.RunEnv = DevEnv
	conf.Web.Host = ""

	require.NoError(t, conf.init())
}
