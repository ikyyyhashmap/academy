job "academy-pg" {
  datacenters = ["dc1"]
  node_pool   = "infra"
  type        = "service"

  group "postgres" {
    count = 1

    constraint {
      attribute = "${attr.unique.hostname}"
      value     = "dell1"
    }

    network {
      mode = "host"
      port "pg" {
        static = 5432
      }
    }

    volume "academy_pg" {
      type      = "host"
      source    = "academy_pg"
      read_only = false
    }

    service {
      name     = "academy-pg"
      port     = "pg"
      provider = "nomad"
    }

    task "postgres" {
      driver = "podman"

      volume_mount {
        volume      = "academy_pg"
        destination = "/var/lib/postgresql/data"
      }

      config {
        image        = "docker.io/library/postgres:16-alpine"
        network_mode = "host"
        args         = ["-c", "listen_addresses=127.0.0.1"]
      }

      env {
        POSTGRES_USER = "academy"
        POSTGRES_DB   = "academy"
      }

      template {
        data        = <<EOH
POSTGRES_PASSWORD={{ with nomadVar "nomad/jobs/academy" }}{{ .pg_password }}{{ end }}
EOH
        destination = "secrets/pg.env"
        env         = true
      }

      resources {
        cpu    = 1000
        memory = 1024
      }
    }
  }
}
