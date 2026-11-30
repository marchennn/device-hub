
package codec

import (
    "errors"
    "testing"

    "device_hub_service/model"
)

func TestGeofenceSlot(t *testing.T) {
    lat := -6.2
    lon := 106.8
    radius := int32(500)

    makeTask := func(slot int32) *model.GeofenceTask {
        return &model.GeofenceTask{
            Slot:            &slot,
            Shape:           model.GeofenceShapeCircle,
            CenterLatitude:  &lat,
            CenterLongitude: &lon,
            RadiusMeter:     &radius,
        }
    }

    // Slot 1 seharusnya bisa dibuat menjadi command.
    command, err := GeofenceSetParam(makeTask(1))
    if err != nil || len(command) == 0 {
        t.Fatalf("slot 1 gagal: %v", err)
    }
    t.Log("Slot 1: command berhasil dibuat")

    // Slot 2 saat ini belum didukung oleh source code.
    _, err = GeofenceSetParam(makeTask(2))
    if !errors.Is(err, ErrGeofenceParamsUnknown) {
        t.Fatalf("slot 2: hasil tidak sesuai, error=%v", err)
    }
    t.Log("Slot 2: parameter belum didukung, task akan tetap PENDING")
}
