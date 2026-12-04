package platform

import "github.com/equalignorecase/Smurfy/internal/updatertheme"

func (*PlatformService) SetUpdaterThemeCSS(css string) {
	updatertheme.SetCSS(css)
}
