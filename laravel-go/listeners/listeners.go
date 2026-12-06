package listeners

import laravel "go.laravel.com"

// All is the application's event listener list. The first version keeps it
// empty; notifications run from the scheduler directly.
var All = []laravel.Listener{}
