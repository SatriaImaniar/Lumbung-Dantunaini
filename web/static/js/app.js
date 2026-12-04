// ==============================================================================
// Lumbung — Client-Side Enhancements (CSP-Strict: no eval, no inline scripts)
// ==============================================================================
(function () {
  "use strict";

  // Inject CSRF token on every HTMX request
  document.addEventListener("htmx:configRequest", function (evt) {
    var meta = document.querySelector('meta[name="csrf-token"]');
    if (meta && meta.content) {
      evt.detail.headers["X-CSRF-Token"] = meta.content;
    }
  });

  // Progressive enhancement: instant theme preview on button click before POST completes
  document.addEventListener("click", function (evt) {
    var btn = evt.target.closest("[data-theme-value]");
    if (!btn) return;
    var val = btn.getAttribute("data-theme-value");
    if (val === "system") {
      document.documentElement.removeAttribute("data-theme");
    } else if (val === "light" || val === "dark") {
      document.documentElement.setAttribute("data-theme", val);
    }
  });

  // Register Alpine CSP components (D-018: @alpinejs/csp compatible)
  document.addEventListener("alpine:init", function () {
    if (!window.Alpine) return;

    window.Alpine.data("mobileSheet", function () {
      return {
        open: false,
        toggle: function () { this.open = !this.open; },
        close: function () { this.open = false; }
      };
    });

    window.Alpine.data("tabletRail", function () {
      return {
        expanded: false,
        toggle: function () { this.expanded = !this.expanded; }
      };
    });

    window.Alpine.data("toastItem", function () {
      return {
        visible: true,
        paused: false,
        dismiss: function () { this.visible = false; },
        pause: function () { this.paused = true; },
        resume: function () { this.paused = false; }
      };
    });

    window.Alpine.data("cspTestWidget", function () {
      return {
        count: 0,
        increment: function () { this.count = this.count + 1; }
      };
    });
  });

  // uPlot CSP test chart initializer (runs only on /dev/csp-test when canvas container exists)
  document.addEventListener("DOMContentLoaded", function () {
    var el = document.getElementById("csp-uplot-chart");
    if (el && window.uPlot) {
      var opts = {
        width: el.clientWidth || 320,
        height: 180,
        series: [
          {},
          { label: "Produksi", stroke: "#2F6B3A", width: 2 }
        ]
      };
      var data = [
        [1, 2, 3, 4, 5, 6, 7],
        [390, 402, 405, 410, 408, 412, 408]
      ];
      new window.uPlot(opts, data, el);
    }
  });
})();
