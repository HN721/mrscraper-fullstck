import { Injectable } from '@nestjs/common';
import { InjectRepository } from '@nestjs/typeorm';
import { Repository } from 'typeorm';
import { Product } from './entities/product.entity';

@Injectable()
export class ProductRepository {
  constructor(
    @InjectRepository(Product)
    private readonly repo: Repository<Product>,
  ) {}

  create(product: Product) {
    return this.repo.save(product);
  }

  findById(id: number) {
    return this.repo.findOne({ where: { id } });
  }

  async updateQty(id: number, qty: number) {
    return this.repo.update(id, { qty });
  }
}
