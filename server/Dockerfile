FROM php:8.3-fpm

# 官方镜像走 deb.debian.org, 国内 apt 会卡在 InRelease 重试, 换阿里云
RUN sed -i 's|http://deb.debian.org|https://mirrors.aliyun.com|g' /etc/apt/sources.list.d/debian.sources \
    && apt-get -o Acquire::Retries=3 update && apt-get install -y --no-install-recommends \
        libicu-dev libonig-dev libzip-dev libpng-dev libjpeg62-turbo-dev libfreetype6-dev unzip curl \
    && docker-php-ext-configure gd --with-freetype --with-jpeg \
    && docker-php-ext-install -j"$(nproc)" pdo_mysql mbstring intl bcmath gd zip \
    && docker-php-ext-enable opcache \
    && rm -rf /var/lib/apt/lists/*

RUN curl -fsSL https://mirrors.aliyun.com/composer/composer.phar -o /usr/local/bin/composer \
    && chmod +x /usr/local/bin/composer

# 容器用 --network host, 只监听本机回环, 不把 9000 暴露到公网
RUN sed -i 's|^listen = .*|listen = 127.0.0.1:9000|' /usr/local/etc/php-fpm.d/*.conf \
    && printf 'upload_max_filesize=150M\npost_max_size=150M\nmemory_limit=512M\n' > /usr/local/etc/php/conf.d/zz-app.ini

WORKDIR /var/www/html
