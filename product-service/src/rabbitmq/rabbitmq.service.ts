import { Injectable, Logger } from '@nestjs/common';
import * as amqp from 'amqplib';

@Injectable()
export class RabbitMQService {
  private connection: any;
  private channel: amqp.Channel;
  private readonly logger = new Logger(RabbitMQService.name);

  private readonly RBMQ_URL = 'amqp://guest:guest@rabbitmq:5672'; 

  async connect() {
    try {
      this.connection = await amqp.connect(this.RBMQ_URL);
      this.channel = await this.connection.createChannel();
      this.logger.log('Connected to RabbitMQ successfully.');
      
   
      await this.channel.assertExchange('orders', 'topic', { durable: true });
      this.logger.log("Exchange 'orders' asserted.");

    } catch (error) {
      this.logger.error('Failed to connect or assert Exchange/Queue:', error.message);
    }
  }

  // ... fungsi publish tetap sama jika Anda menggunakannya ...
  async publish(queue: string, data: any) {
    if (!this.channel) await this.connect();
    await this.channel.assertQueue(queue); // Ini hanya untuk direct queue, mungkin tidak diperlukan jika hanya pakai exchange
    this.channel.sendToQueue(queue, Buffer.from(JSON.stringify(data)));
  }

  /**
   * Mengonsumsi pesan dari Queue yang terikat ke Exchange 'orders' dengan routing key tertentu.
   * @param queueName Nama Queue yang akan dibuat dan diikat (misal: 'product.service.orders')
   * @param bindingKey Routing Key yang akan didengarkan (misal: 'order.created')
   * @param callback Fungsi callback untuk memproses pesan
   */
  async consume(queueName: string, bindingKey: string, callback: (msg: amqp.ConsumeMessage) => void) {
    if (!this.channel) await this.connect();

    // 1. Declare Queue (Durable=true agar aman restart)
    const q = await this.channel.assertQueue(queueName, { durable: true });
    this.logger.log(`Queue '${q.queue}' asserted.`);

    // 2. Bind Queue ke Exchange 'orders' dengan Routing Key
    await this.channel.bindQueue(q.queue, 'orders', bindingKey);
    this.logger.log(`Queue '${q.queue}' bound to Exchange 'orders' with key '${bindingKey}'.`);

    // 3. Consume
    this.channel.consume(q.queue, (msg) => {
        if (msg !== null) {
            callback(msg);
            // Gunakan `this.channel.ack(msg);` jika Anda ingin menggunakan `Acknowledgement`
            this.channel.ack(msg); // Default Go Publish menggunakan DeliveryMode: amqp.Persistent, jadi sebaiknya pakai ack.
        }
    }, { noAck: false }); // Ubah noAck menjadi false untuk menggunakan ack manual
    this.logger.log(`Consumer started for queue '${q.queue}'.`);
  }
}