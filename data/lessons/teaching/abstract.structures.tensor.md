# Produtos Tensoriais

**Produto tensorial:** $M \otimes_R N$ lineariza aplicações bilineares: é o alvo universal para aplicações $R$-bilineares definidas em $M \times N$. Concretamente, é gerado por símbolos $m \otimes n$ com as relações de bilinearidade impostas.

## Exemplo resolvido: Z/6 ⊗ Z/4 tem ordem 2

Calcule por meio de $\mathbb Z/m \otimes \mathbb Z/n \cong \mathbb Z/\gcd(m,n)$:
1. $\gcd(6, 4) = 2$.
2. Logo o tensor é $\mathbb Z/2$: ordem 2.
3. Torção contra torção colapsa para o seu divisor comum; o tensor detecta apenas a torção compartilhada.

Assim, tensorizar cíclicos finitos mede a sobreposição, não o tamanho: entradas coprimas tensorizam para zero.

## Exemplo resolvido: Q ⊗ Z/5 = 0

Elimine a torção com a divisibilidade:
1. Qualquer $q \otimes \bar{a} = (q/5 \cdot 5) \otimes \bar{a} = (q/5) \otimes 5\bar{a} = (q/5) \otimes 0 = 0$.
2. Deslizar o fator 5 de um lado para o outro usa a divisibilidade de $\mathbb Q$ contra a torção de $\mathbb Z/5$.
3. Todo gerador se anula: o tensor é 0.

Assim, divisível contra torção sempre morre; o tensor enxerga apenas a estrutura compatível.

## Mudança de base

$M \otimes_R R \cong M$: tensorizar com o anel base não faz nada (posto preservado: $\mathbb Z^2$ permanece com posto 2). A localização é uma mudança de base: $S^{-1}R \otimes_R M \cong S^{-1}M$.
