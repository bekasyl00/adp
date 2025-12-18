package Hotel


import "fmt"


type Room struct {
RoomNumber string
Type string
PricePerNight float64
IsOccupied bool
}


type Hotel struct {
Rooms map[string]Room
}


func NewHotel() *Hotel {
return &Hotel{Rooms: make(map[string]Room)}
}


func (h *Hotel) AddRoom(number, roomType string, price float64) {
h.Rooms[number] = Room{RoomNumber: number, Type: roomType, PricePerNight: price}
}


func (h *Hotel) CheckIn(number string) {
room := h.Rooms[number]
room.IsOccupied = true
h.Rooms[number] = room
}


func (h *Hotel) CheckOut(number string) {
room := h.Rooms[number]
room.IsOccupied = false
h.Rooms[number] = room
}


func (h *Hotel) ListVacantRooms() {
for _, r := range h.Rooms {
if !r.IsOccupied {
fmt.Println(r.RoomNumber, r.Type)
}
}
}