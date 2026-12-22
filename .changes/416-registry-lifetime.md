### Fixed

- The proxy-pool rotation registry now keys databases weakly and removes its entry when the database handle is collected, so repeated database lifecycles no longer retain closed handles.
