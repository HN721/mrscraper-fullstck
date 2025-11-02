import { Injectable } from '@nestjs/common';
import { ProductRepository } from './product.repository';
import { CreateProductDto } from './dto/create-product.dto';
import { RedisService } from '../redis/redis.service';
import { RabbitMQService } from '../rabbitmq/rabbitmq.service';
import { Product } from './entities/product.entity';

@Injectable()
export class ProductService {
  constructor(
    private readonly productRepo: ProductRepository,
    private readonly redisService: RedisService,
    private readonly rabbitService: RabbitMQService,
  ) {}

  async createProduct(dto: CreateProductDto): Promise<Product> {
    const product = await this.productRepo.create(dto as Product);

    // Emit event ke RabbitMQ
    await this.rabbitService.publish('product.created', product);

    return product;
  }

  async getProductById(id: number): Promise<Product | null> {
    const cacheKey = `product:${id}`;
    const cached = await this.redisService.get(cacheKey);

    if (cached) return JSON.parse(cached);

    const product = await this.productRepo.findById(id);
if (!product) return null;
product.price = parseFloat(product.price as any);    
    if (product) await this.redisService.set(cacheKey, JSON.stringify(product), 60); // cache 60 detik

    return product;
  }

  async handleOrderCreated(event: any) {
    const { productId } = event;
    const product = await this.productRepo.findById(productId);
    if (product && product.qty > 0) {
      await this.productRepo.updateQty(productId, product.qty - 1);
      console.log(`Reduced qty of product ${productId} by 1`);
    }
  }
}
