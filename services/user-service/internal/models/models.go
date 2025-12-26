package models

// Re-export from shared package for backward compatibility
// Services should import from hola/pkg/models directly
import sharedmodels "hola/pkg/models"

type User = sharedmodels.User

var ParseUUID = sharedmodels.ParseUUID
