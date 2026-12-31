# Kafka listener

`NewListener(brokers, topics, groupID)` joins a Kafka consumer group. A group
with no committed offsets starts at the earliest available records.

Call `Listen(ctx, handle)` to process records in order within each assigned
partition. The handler returns after persisting its result. The listener then
commits that record's offset synchronously. Handler and commit failures stop
the listener. The handler must tolerate redelivery after an unconfirmed commit
or a restart.

`Record` contains the value, key, timestamp, topic, partition, offset, and high
watermark. Cancel the context to stop consumption, then call `Close`.
