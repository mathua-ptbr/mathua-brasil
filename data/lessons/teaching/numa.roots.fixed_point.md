# Iteração de Ponto Fixo

**Iteração de ponto fixo:** reescreva a equação como $x = g(x)$ e gere a sequência $x_{k+1} = g(x_k)$, que converge para um ponto fixo quando a inclinação de $g$ é suficientemente pequena.

## Transformando uma raiz em um ponto fixo

Qualquer equação pode ser rearranjada na forma x igual a alguma função de x, e um valor que é igual à sua própria imagem é um ponto fixo. Iterar a função a partir de um palpite inicial caminha em direção a esse valor. O rearranjo importa: a mesma raiz pode ser alcançada por um rearranjo convergente ou perdida por um divergente.

## Resolvido: uma iteração geométrica

Com $g(x) = 1 + x/2$ e um valor inicial igual a zero, os iterados são um, um e meio, e um e três quartos. Cada passo reduz pela metade a distância até o ponto fixo, que é dois, então a iteração converge de forma constante. A inclinação do lado direito é um meio, e é o seu tamanho pequeno que impulsiona a convergência.

## A condição de contração

A iteração converge quando a inclinação absoluta do lado direito é menor que um nas proximidades do ponto fixo, porque cada passo encolhe o erro por esse fator. Uma inclinação próxima de um dá convergência lenta, e uma inclinação acima de um em valor absoluto causa divergência. Encontrar um rearranjo cuja inclinação seja pequena é a arte prática do método.
