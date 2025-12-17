#!/bin/bash

# --- CONFIGURATION (Based on your docker-compose.yml) ---

# 1. Database Container and Credentials
DB_CONTAINER="postgres_db"
# These should ideally be set in your environment (or a .env file you source).
# The script will try to use the credentials you use to run the container.
DB_USER=appuser 
DB_NAME=appdb 

# 2. Application Storage Paths (These are paths RELATIVE to where you run this script/docker-compose)
# If your docker-compose.yml is in /app, and you run this script from /app, these are correct.
APP_STORAGE_PATHS=(
    "main_service_uploads"
    "main_service_videos"
    "order_service_uploads"
)

# 4. Ensure Application Storage Folders Exist
for path in "${APP_STORAGE_PATHS[@]}"; do
    if [ ! -d "$path" ]; then
        echo "Creating missing storage directory: $path"
        mkdir -p "$path"
    fi
done

# 3. Backup Destination
BACKUP_DIR="./backups" # Places the backup in your home directory
# --- END CONFIGURATION ---

# --- Script Execution ---

mkdir -p $BACKUP_DIR
TIMESTAMP=$(date +%Y%m%d_%H%M%S)
DB_DUMP_FILE="db_dump_$TIMESTAMP.sql"
BACKUP_FILE="$BACKUP_DIR/full_backup_$TIMESTAMP.tar.gz"
TEMP_DB_PATH="$BACKUP_DIR/$DB_DUMP_FILE"

echo "### Starting Docker Application Backup ###"
echo "Target Database: $DB_NAME on container $DB_CONTAINER"
echo "Target Storage Paths: ${APP_STORAGE_PATHS[*]}"
echo "Output file: $BACKUP_FILE"
echo "----------------------------------------"

# 1. Database Backup (PostgreSQL)
echo "1/2: Backing up PostgreSQL database..."

# Check if DB_USER is set
if [ -z "$DB_USER" ]; then
    echo "ERROR: POSTGRES_USER environment variable is not set. Please source your .env file or set variables."
    exit 1
fi

# The docker exec command runs pg_dump inside the running container.
# It uses the PGPASSWORD environment variable inside the exec context for a non-interactive password entry.
docker exec -t $DB_CONTAINER pg_dump -U $DB_USER -d $DB_NAME > $TEMP_DB_PATH

if [ $? -eq 0 ]; then
    echo "PostgreSQL dump successful: $DB_DUMP_FILE"
else
    echo "ERROR: Database dump failed. Check container status and credentials."
    exit 1
fi

# 2. Archive and Compress Data
echo "2/2: Archiving database dump and application storage volumes..."

# Build the list of files/folders to archive. It starts with the temporary DB dump.
# We include the temporary dump file ($DB_DUMP_FILE) first, and then iterate through the storage paths.
ARCHIVE_ITEMS=($DB_DUMP_FILE)

for path in "${APP_STORAGE_PATHS[@]}"; do
    if [ -d "$path" ]; then
        ARCHIVE_ITEMS+=("$path")
    else
        echo "WARNING: Storage path '$path' not found. Skipping."
    fi
done

# We use the -C option to change directory to $BACKUP_DIR before adding the DB dump,
# and then add the application storage paths relative to the current working directory (where the script is run).
tar -czvf $BACKUP_FILE -C $BACKUP_DIR $DB_DUMP_FILE "${APP_STORAGE_PATHS[@]}"

if [ $? -eq 0 ]; then
    echo "Archiving successful. Backup saved to $BACKUP_FILE"
    
    # 3. Clean up the temporary database dump file
    rm $TEMP_DB_PATH
    echo "Cleaned up temporary database file."
else
    echo "ERROR: Archiving failed. Check permissions and paths."
    # Important: Do NOT exit here, ensure cleanup happens if possible.
fi

echo "----------------------------------------"
echo "Backup complete! File size: $(du -sh $BACKUP_FILE | awk '{print $1}')"