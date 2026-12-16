module webtyp.com/sqlt/tests

go 1.26.8

replace (
	webtyp.com/sqlt => ../
	webtyp.com/storage => ../../storage
)

require (
	webtyp.com/ddl v0.0.65
	webtyp.com/fmt v1.0.3
	webtyp.com/model v0.2.35
	webtyp.com/sqlt v0.0.32
	webtyp.com/storage v0.2.9
)
