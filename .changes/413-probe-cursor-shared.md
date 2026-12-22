### Fixed

- The dashboard probe cursor is now shared per database and pool like the production cursor, so probing a freshly-read pool row no longer restarts at the first URL.
