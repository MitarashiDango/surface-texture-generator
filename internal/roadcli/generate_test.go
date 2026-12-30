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

func startBlockedMapWrites(t *testing.T) (map[mapKind]chan error, <-chan error) {
	finish := map[mapKind]chan error{mapAlbedo: make(chan error), mapNormal: make(chan error)}
	result := make(chan error, 1)
	go func() {
		result <- writeMapsConcurrently([]mapKind{mapAlbedo, mapNormal, mapAO}, 2, func(kind mapKind) error {
			done, ok := finish[kind]
			if !ok {
				t.Errorf("unexpected write of %s", kind.name)
				return nil
			}
			return <-done
		})
	}()
	synctest.Wait()
	return finish, result
}

func TestWriteMapsStopsOnFailureAndReportsTheFirstErrorInMapOrder(t *testing.T) {
	albedoError := errors.New("albedo failed")
	normalError := errors.New("normal failed")
	tests := []struct {
		name                      string
		first, second             mapKind
		firstErr, secondErr, want error
	}{
		{"normal fails then albedo succeeds", mapNormal, mapAlbedo, normalError, nil, normalError},
		{"normal fails then albedo fails", mapNormal, mapAlbedo, normalError, albedoError, albedoError},
		{"albedo fails then normal fails", mapAlbedo, mapNormal, albedoError, normalError, albedoError},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				finish, result := startBlockedMapWrites(t)
				finish[test.first] <- test.firstErr
				synctest.Wait()
				if len(result) != 0 {
					t.Errorf("returned before the %s write finished", test.second.name)
				}
				finish[test.second] <- test.secondErr
				if err := <-result; err != test.want {
					t.Errorf("error = %v; want %v", err, test.want)
				}
			})
		})
	}
}
