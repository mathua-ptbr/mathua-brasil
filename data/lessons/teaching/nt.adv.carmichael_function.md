# A Função de Carmichael

**Função de Carmichael:** $\lambda(n)$ é o expoente do grupo multiplicativo módulo $n$: o menor inteiro positivo $k$ tal que $a^k \equiv 1 \pmod n$ para todo $a$ coprimo com $n$. Ela divide a função totiente de Euler $\varphi(n)$ e pode ser estritamente menor.

## O expoente do grupo de unidades

Para uma potência de primo $p^e$, $\lambda(p^e) = \varphi(p^e) = p^{e-1}(p-1)$, exceto para potências de 2 com $e \ge 3$, em que $\lambda(2^e) = 2^{e-2}$. Para um produto de potências de primos coprimos entre si, $\lambda$ é o mínimo múltiplo comum dos valores nos fatores.

## Resolvido: potências de primos e produtos

1. $\lambda(8) = 2^{3-2} = 2$, enquanto $\varphi(8) = 4$.
2. $\lambda(9) = \varphi(9) = 6$.
3. $\lambda(10) = \operatorname{lcm}(\lambda(2),\lambda(5)) = \operatorname{lcm}(1,4) = 4$.
4. $\lambda(15) = \operatorname{lcm}(2,4) = 4$.

## Carmichael versus Euler

O teorema de Euler diz que $a^{\varphi(n)} \equiv 1$, mas o expoente $\varphi(n)$ não precisa ser mínimo. O grupo módulo 8 tem expoente 2, embora $\varphi(8) = 4$: todo quadrado ímpar é 1 módulo 8. A função de Carmichael é o expoente exato, e é o módulo correto para o RSA quando a chave é construída a partir de $\lambda(n)$ em vez de $\varphi(n)$.
