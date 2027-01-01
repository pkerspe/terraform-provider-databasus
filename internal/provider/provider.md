A Provider to manage your Databasus (<https://databasus.com/>) configuration using Terraform.

This provider is still in an early stage and currently supports a reduced set of resources only.

Additional resources will be added over time, but in a demand driven way due to limited development capacity.
If you need a specific resource please open a feature request ticket in the github repository: <https://github.com/pkerspe/terraform-provider-databasus/issues>

Please note that this provider is not developed by the Databasus team and not supported by them, in fact not even encouraged to use an IaC approach for configuration since it is not in line with their goals for the tool. As such, provider support could break with any new release of Databasus.

To limit risk please make sure to match the Provider release version with the Databasus version you are using.

Provider Support Map:

| Provider Version | Tested Databasus Version          |
|------------------|-----------------------------------|
| v0.1.x - v0.6.x  | v3.32.2                           |
| v0.7.x - v0.8.0  | v3.40.0                           |
| v0.8.1 - v0.8.x  | v3.42.0                           |
| v0.9.0 - v0.9.x  | v3.45.0                           |
| v0.10.0 - v0.10.x| v3.73.x                           |
| v0.11.0 - v0.11.x| v3.87.0                           |

## Getting Started

To configure a backup for a Database you need to configure at least 4 resources:

1.) The workspace where the database and backup lives in

2.) the storage where the backups are to be stored

3.) the Database configuration itself of the database to be backed up

4.) the Backup Configuration that links all the pieces together and defines the schedule for backup execution and retention settings

Here is an example for a minimal setup using a local storage and a minimalist backup configuration mostly using the default values:

````terraform
# create workspace where all configuration lives in
resource "databasus_workspace" "example" {
  name = "my-workspace"
}

# create a simple local storage (storing files on the databasus host directly)
resource "databasus_storage_local" "example" {
  name         = "my-local-storage"
  workspace_id = resource.databasus_workspace.example.id
}

# configuring the database to be backed up
resource "databasus_database_postgresql" "example" {
  name            = "my-postgres-db"
  database        = "test_db"
  host            = "db"
  port            = 5432
  ssl_mode        = "disable"
  username        = "admin"
  password        = "admin"
  include_schemas = ["public"]
  workspace_id    = resource.databasus_workspace.example.id
}

# creating the actual backup configuration with backup settings and linking the database and storage together
resource "databasus_backup_config" "example" {
  interval              = "DAILY"
  time_of_day           = "08:00"
  retention_policy_type = "COUNT"
  retention_count       = 30
  storage_id            = resource.databasus_storage_local.example.id
  database_id           = resource.databasus_database_postgresql.example.id
}
````
