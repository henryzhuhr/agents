from importlib.util import find_spec
from unittest import TestCase, skipUnless


@skipUnless(find_spec("fastapi"), "Install the http extra to test the service")
class HealthTest(TestCase):
    def test_health_route(self):
        from python_app.web import app, health

        routes = {
            (route.path, method): route.endpoint
            for route in app.routes
            for method in route.methods
        }
        self.assertIs(routes["/healthz", "GET"], health)
        self.assertEqual(health(), {"status": "ok"})
