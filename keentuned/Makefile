VERSION = 3.1.0
.PHONY: all clean daemon cli

PKGPATH=pkg
CURDIR=$(shell pwd)
PYDIR=$(shell which python3)
PREFIX     ?= /usr
CONFDIR    ?= /etc
LIBEXEC    ?= libexec
BINDIR      = $(DESTDIR)$(PREFIX)/bin
SYSCONFDIR  = $(DESTDIR)$(CONFDIR)
SYSTEMDDIR  = $(DESTDIR)$(PREFIX)/lib/systemd/system
MANDIR 	   ?= $(DESTDIR)/usr/share/man
SRCVERSION  = $(shell git rev-parse --short HEAD 2>/dev/null)
ATUNEVERSION = $(VERSION)$(if $(SRCVERSION),($(SRCVERSION)))
SHELL = /bin/bash
LDFLAGS_BASE = -s -w \
               -extldflags "-static" \
               -extldflags "-zrelro" \
               -extldflags "-znow" \
               -extldflags "-ftrapv" \
               -linkmode=external
GOFLAGS = -ldflags "$(LDFLAGS_BASE)"

all: abs-python daemon cli 

abs-python:
	@if [ $(PYDIR) ] ; then \
		sed -i "s?ExecStart=python3?ExecStart=$(PYDIR)?g" $(CURDIR)/misc/keentuned.service; \
	else \
		echo "no python3 exists."; \
	fi

daemon:
	cd daemon && go build -mod=vendor -v $(GOFLAGS) -o ../$(PKGPATH)/keentuned

cli:
	cd cli && go build -mod=vendor -v $(GOFLAGS) -o ../$(PKGPATH)/keentune

clean:
	rm -rf $(PKGPATH)/*

install: 
	@echo "BEGIN INSTALL keentuned"
	mkdir -p $(BINDIR)
	mkdir -p $(SYSCONFDIR)/keentune/keentuned/
	mkdir -p $(SYSCONFDIR)/dbus-1/system.d/
	mkdir -p $(SYSTEMDDIR)
	mkdir -p ${MANDIR}/man5/
	mkdir -p ${MANDIR}/man7/
	mkdir -p ${MANDIR}/man8/
	mkdir -p $(DESTDIR)$(PREFIX)/share/bash-completion/completions/
	install -m 0755 $(PKGPATH)/keentune $(BINDIR)
	install -m 0755 $(PKGPATH)/keentuned $(BINDIR)
	cp -rf misc/examples/* $(SYSCONFDIR)/keentune/keentuned
	sed -i "0,/\(^LOGFILE_LEVEL\\s*\)=.*/s//\1= INFO/" misc/keentuned.conf
	install -m 0644 misc/keentuned.conf $(SYSCONFDIR)/keentune/keentuned/
	install -m 0644 misc/keentuned.service $(SYSTEMDDIR)
	install -m 0644 misc/dbus.conf $(SYSCONFDIR)/dbus-1/system.d/com.keentuned.conf
	
	install -D -m 0644 misc/man/keentune.8 ${MANDIR}/man8/keentune.8
	install -D -m 0644 misc/man/keentuned.8 ${MANDIR}/man8/keentuned.8
	install -D -m 0644 misc/man/keentuned.conf.5 ${MANDIR}/man5/keentuned.conf.5
	install -D -m 0644 misc/man/keentune-benchmark.7 ${MANDIR}/man7/keentune-benchmark.7
	install -D -m 0644 misc/man/keentune-param.7 ${MANDIR}/man7/keentune-param.7
	install -D -m 0644 misc/man/keentune-profile.7 ${MANDIR}/man7/keentune-profile.7
	install -D -m 0755 misc/keentune.bash $(DESTDIR)$(PREFIX)/share/bash-completion/completions/
	@echo "END INSTALL keentuned"

startup:
	systemctl daemon-reload
	systemctl restart keentuned
	systemctl restart keentuned

run: all install startup

check: run
	cd ${CURDIR}/test && python3 main.py

authors:
		git shortlog --summary --numbered --email|grep -v openeuler-ci-bot|sed 's/<root@localhost.*//'| awk '{$$1=null;print $$0}'|sed 's/^[ ]*//g' > AUTHORS
