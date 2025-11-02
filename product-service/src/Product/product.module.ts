import { forwardRef, Module } from '@nestjs/common';
import { TypeOrmModule } from '@nestjs/typeorm';
import { Product } from './entities/product.entity';
import { ProductService } from './product.service';
import { ProductController } from './product.controller';
import { ProductRepository } from './product.repository';
import { RabbitMQModule } from '../rabbitmq/rabbitmq.module';
import { RedisModule } from 'src/redis/redis.module';

@Module({
imports: [
    TypeOrmModule.forFeature([Product]),
    RedisModule,
    forwardRef(() => RabbitMQModule),
  ],  controllers: [ProductController],
  providers: [ProductService, ProductRepository],
    exports: [ProductService],

})
export class ProductModule {}
