package testutil

import (
	"testing"

	"fanfiction.moe/internal/config"
	settingssvc "fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/upload"

	"github.com/stretchr/testify/mock"
)

func ExpectStaging(t *testing.T, uploadSvc *upload.MockService) {
	t.Helper()

	settingsSvc := settingssvc.NewMockService(t)
	settingsSvc.EXPECT().Get(mock.Anything, config.SettingUploadDir).Return(t.TempDir()).Maybe()
	staging := upload.NewService(settingsSvc, nil, nil, nil)

	uploadSvc.EXPECT().Stage(mock.Anything, mock.Anything).RunAndReturn(staging.Stage).Maybe()
	uploadSvc.EXPECT().Discard(mock.Anything).Run(staging.Discard).Maybe()
}
