#!/bin/bash

mkdir -p /var/run/zabbix /var/log/zabbix 
chown zabbix:zabbix /var/run/zabbix /var/log/zabbix

# Генерация конфига Zabbix Agent
cat > /etc/zabbix/zabbix_agentd.conf << EOF
PidFile=/var/run/zabbix/zabbix_agentd.pid
LogFile=/var/log/zabbix/zabbix_agentd.log
LogFileSize=0
Server=zabbix,127.0.0.1 
ServerActive=zabbix
Hostname=app-container
ListenPort=10050
ListenIP=0.0.0.0
StartAgents=3
Timeout=30
EnableRemoteCommands=1
DebugLevel=3
EOF

# Запуск Zabbix Agent в фоне
service zabbix-agent start

# Запуск основного приложения
exec "$@"