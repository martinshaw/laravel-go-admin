# Authorization

Panel `CanAccess` runs first. Then resource `Policy()` methods: `ViewAny`, `View`, `Create`, `Update`, `Delete`. A nil method allows the action. Denied `ViewAny` hides the nav item and returns 403.
