# Nushell config of the course user. The trainer (`lesson`, `check`) is loaded
# from /opt/training; the welcome text replaces Nushell's banner.
$env.config.show_banner = false
$env.config.history.file_format = "plaintext"

source /opt/training/trainer.nu

course welcome
