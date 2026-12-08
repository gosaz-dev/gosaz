// Package api implements REST viewsets, serializers, routing, pagination, and
// content negotiation for Gosaz HTTP endpoints.
//
// Applications register ViewSet implementations (such as BaseViewSet via
// NewBaseViewSet or ConfigurableViewSet via NewConfigurableViewSet and
// ViewSetConfig) on a Router created with NewRouter. Input parsing and output
// shaping use Serializer implementations (ModelSerializer, BaseSerializer),
// alongside Pagination, ContentNegotiator, FilterSet, and Settings.
//
// Router.RegisterRoutes mounts endpoints onto a server.Router. Viewsets query
// models through package orm, apply URL query filters with package filter
// (ApplyFilterSetToViewSet), and can be scaffolded into api.go by codegen.
//
// See https://gosaz-dev.github.io/gosaz/docs/api/overview for the guide.
package api
