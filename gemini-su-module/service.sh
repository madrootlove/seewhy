#!/system/bin/sh

MODDIR=${0%/*}

# Start the Go compiled WebUI and MCP Server securely
$MODDIR/geminisu-server > $MODDIR/server.log 2>&1 &
