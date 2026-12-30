# Algoritmo de Euclides para o MDC

O **máximo divisor comum (MDC)** de dois números inteiros é o maior inteiro que divide ambos sem deixar resto. O **algoritmo de Euclides** é um método eficiente para encontrar o MDC.

## O Algoritmo de Euclides

Dados os inteiros $a$ e $b$ com $a > b > 0$:
1. Divida $a$ por $b$: $a = bq + r$ onde $0 \le r < b$
2. Se $r = 0$, então $\gcd(a, b) = b$
3. Caso contrário, substitua $(a, b)$ por $(b, r)$ e repita

## Resolvido: MDC de 252 e 105

Encontre $\gcd(252, 105)$.

Passo 1: $252 = 105 \times 2 + 42$
Passo 2: $105 = 42 \times 2 + 21$
Passo 3: $42 = 21 \times 2 + 0$

O último resto não nulo é 21, logo $\gcd(252, 105) = 21$.

## Resolvido: MDC de 48 e 18

Encontre $\gcd(48, 18)$.

Passo 1: $48 = 18 \times 2 + 12$
Passo 2: $18 = 12 \times 1 + 6$
Passo 3: $12 = 6 \times 2 + 0$

$\gcd(48, 18) = 6$

## Por Que Funciona

Qualquer divisor comum de $a$ e $b$ também divide $r = a - bq$, portanto $\gcd(a,b) = \gcd(b,r)$. Os restos ficam cada vez menores a cada passo, até chegar a zero.

**Prática:**
- $\gcd(1071, 462)$
- $\gcd(123, 45)$
