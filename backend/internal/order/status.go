package order

// Status is the persisted lifecycle value of an order.
type Status string

const (
	StatusBooked           Status = "booked"
	StatusAtHub            Status = "at_hub"
	StatusAssigned         Status = "assigned"
	StatusPickedUp         Status = "picked_up"
	StatusInTransit        Status = "in_transit"
	StatusOutForDelivery   Status = "out_for_delivery"
	StatusDelivered        Status = "delivered"
	StatusFailed           Status = "failed"
	StatusRescheduled      Status = "rescheduled"
	StatusReturnedToSender Status = "returned_to_sender"
	StatusCancelled        Status = "cancelled"
)
