package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&AdminGrant{},
	&AdminRevoke{},
	&MigrateV1{},
}
