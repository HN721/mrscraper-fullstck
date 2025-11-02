import { Module } from '@nestjs/common';
import { TypeOrmModule } from '@nestjs/typeorm';
import { ProductModule } from './Product/product.module';
import { Product } from './Product/entities/product.entity';
import { RabbitMQModule } from './rabbitmq/rabbitmq.module';
import { RedisModule } from './redis/redis.module';

@Module({
  imports: [
    TypeOrmModule.forRoot({
      type: 'mysql',
      host: 'mysql_product',
      port:  3306,
      username:  'user',
      password:  'password',
      database:  'product_db',
      entities: [Product],
      synchronize: true, // hanya untuk dev, nonaktifkan di production
    }),
    ProductModule,
    RedisModule,
    RabbitMQModule,
  ],
})
export class AppModule {}
