package roadcli

import (
	"errors"
	"testing"
	"testing/synctest"
)

func TestWriteMapsLimitsConcurrentConversionsAndWrites(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := make(chan mapKind, len(roadMaps))
		resume := make(chan struct{})
		go func() {
			err := writeMapsConcurrently(roadMaps, 2, func(kind mapKind) error {
				started <- kind
				<-resume
				return nil
			})
			if err != nil {
				t.Error(err)
			}
		}()

		synctest.Wait()
		if got := len(started); got != 2 {
			t.Errorf("%d maps started; want 2", got)
		}
		close(resume)
		synctest.Wait()
		if got := len(started); got != len(roadMaps) {
			t.Errorf("%d maps started in total; want %d", got, len(roadMaps))
		}
	})
}

func TestWriteMapsStopsOnFailureAndReportsTheFirstErrorInMapOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		finishAlbedo := make(chan struct{})
		albedoError := errors.New("albedo failed")
		result := make(chan error, 1)
		go func() {
			result <- writeMapsConcurrently([]mapKind{mapAlbedo, mapNormal, mapAO}, 2, func(kind mapKind) error {
				switch kind {
				case mapAlbedo:
					<-finishAlbedo
					return albedoError
				case mapNormal:
					return errors.New("normal failed")
				default:
					t.Errorf("started %s after a failure", kind.name)
					return nil
				}
			})
		}()

		synctest.Wait()
		if len(result) != 0 {
			t.Error("returned before the albedo write finished")
		}
		close(finishAlbedo)
		if err := <-result; err != albedoError {
			t.Errorf("error = %v; want %v", err, albedoError)
		}
	})
}
