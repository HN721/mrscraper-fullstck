import { forwardRef, Module, OnModuleInit } from '@nestjs/common';
import { RabbitMQService } from './rabbitmq.service';
import { ProductService } from '../Product/product.service';
import { ProductModule } from 'src/Product/product.module';

@Module({
  imports: [forwardRef(() => ProductModule)],
  providers: [RabbitMQService],
  exports: [RabbitMQService],
})
export class RabbitMQModule implements OnModuleInit {
  constructor(
    private readonly rabbit: RabbitMQService, 
    private readonly productService: ProductService // Asumsi ProductService sudah ada
  ) {}

  async onModuleInit() {
    await this.rabbit.connect(); 

    const queueName = 'product_service_order_created_queue'; // Nama Queue yang spesifik untuk layanan ini
    const bindingKey = 'order.created'; // Routing Key yang dipublikasikan oleh Go

    // Listener untuk event order.created
    await this.rabbit.consume(queueName, bindingKey, async (msg) => {
      try {
        const event = JSON.parse(msg.content.toString());
        // Lakukan pemrosesan, misalnya:
        // { orderId: 123, items: [...] }
        await this.productService.handleOrderCreated(event);
        
        // Logika pengakuan (Ack) sudah ada di service.ts
        // Jika pemrosesan gagal dan ingin NACK, Anda bisa melakukannya di sini.
        console.log(`Pesan diproses: ${JSON.stringify(event)}`);
        
      } catch (error) {
        console.error('Error processing message:', error.message);
        // Jika terjadi error, pesan tidak di-ACK, dan tergantung konfigurasi RabbitMQ, 
        // pesan akan dikirim ulang (jika menggunakan NACK/Reject).
        // Karena kita menggunakan ACK, jika ada error, pesan tetap di-ACK untuk menghindari looping.
        // Jika ingin NACK: this.rabbit.channel.nack(msg);
      }
    });
  }
}