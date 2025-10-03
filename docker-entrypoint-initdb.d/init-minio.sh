#!/bin/sh
set -e

/usr/bin/mc alias set myminio http://localhost:9000 minioadmin minioadmin;

/usr/bin/mc mb myminio/my-bucket-name;

/usr/bin/mc policy set download myminio/my-bucket-name;

exit 0