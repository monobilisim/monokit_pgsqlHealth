package main

import (
	"os"

	"github.com/jackc/pgx/v5"
	lib "github.com/monobilisim/monokit_lib"
)

// comes from -ldflags "-X 'main.version=version'" flag in ci build
var (
	version     string
	pluginName  string   = "pgsqlHealth"
	up          string   = "up"
	down        string   = "down"
	configFiles []string = []string{"db.yml"}
)

var Connection *pgx.Conn

func main() {
	if len(os.Args) > 1 {
		lib.HandleCommonPluginArgs(os.Args, version, configFiles)
		return
	}

	err := lib.InitConfig(configFiles...)
	if err != nil {
		panic("Failed to initialize config: " + err.Error())
	}

	logger, err := lib.InitLogger()
	if err != nil {
		panic("Failed to initialize logger: " + err.Error())
	}

	lib.InitializeDatabase()

	if !lib.DBConfig.PostgreSQL.Alarm.Enabled {
		logger.Info().Msg("PostgreSQL Health monitoring plugin is disabled in configuration. Exiting plugin.")
		return
	}

	logger.Info().Msg("Starting PostgreSQL Health monitoring plugin...")

	containers, err := FindPostgresContainers(logger)
	if err != nil {
		logger.Warn().Err(err).Msg("Failed to list Docker containers, skipping PostgreSQL container check.")
	} else {
		CheckPostgresContainers(logger, containers)
	}

	Connection, err = CheckUp(logger, containers)
	if err != nil {
		logger.Error().Err(err).Msg("Failed to establish PostgreSQL connection. Exiting plugin.")
		lib.ReportCheck(lib.Check{Section: "PostgreSQL Access", Name: "Connection", OK: false, Value: err.Error(), Expected: "connected"})
		Connection = nil
		return
	}

	if Connection == nil {
		logger.Error().Msg("PostgreSQL connection is not established. Exiting plugin.")
		lib.ReportCheck(lib.Check{Section: "PostgreSQL Access", Name: "Connection", OK: false, Value: "not established", Expected: "connected"})
		return
	}

	lib.ReportCheck(lib.Check{Section: "PostgreSQL Access", Name: "Connection", OK: true, Value: "connected", Expected: "connected"})

	LogUptime(logger)

	if lib.DBConfig.PostgreSQL.LongQuery.Enabled {
		CheckLongRunningQueries(logger)
	}

	CheckProcessCount(logger)

	CheckActiveQueryCount(logger)

	CheckConnectionPercent(logger)

	if lib.DBConfig.PostgreSQL.WalG.Enabled && walgDue() && findWalG(logger, containers) {
		CheckWalGVerify(logger)
		CheckWalGBackupAge(logger)
	}

	if lib.DBConfig.PostgreSQL.Patroni.Enabled {
		CheckPatroniConfig(logger)
		CheckPatroniService(logger)
		CheckPatroniAPI(logger)
		CheckPatroniRoleChanges(logger)
		CheckPatroniMemberStates(logger)
		CheckPatroniClusterSize(logger)
		SavePatroniMembers(logger)
	}

	if lib.DBConfig.PostgreSQL.Consul.Enabled {
		CheckConsulService(logger)
		CheckConsulPorts(logger)
		CheckConsulCatalog(logger)
		CheckConsulMembers(logger)
	}

	if lib.DBConfig.PostgreSQL.HAProxy.Enabled {
		CheckHAProxyService(logger)
		CheckHAProxyConfig(logger)
		CheckHAProxyPorts(logger)
	}

	if lib.DBConfig.PostgreSQL.PMMAgent.Enabled {
		CheckPMM(logger)
	}
}
