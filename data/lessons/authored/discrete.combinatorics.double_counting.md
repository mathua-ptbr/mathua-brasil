# Contando o mesmo conjunto de duas maneiras

## O método

Contagem dupla significa contar uma mesma coleção de duas maneiras diferentes e igualar os resultados. A equação é o resultado, e muitas vezes é a única forma de provar uma identidade sobre coeficientes binomiais.

## Uma contagem resolvida

Quantos subconjuntos de um conjunto de \(n\) elementos contêm um elemento em particular? Todo subconjunto dos outros \(n-1\) elementos pode ser acrescido desse elemento, então a resposta é \(2^{n-1}\).

O mesmo número vem da contagem de pares da forma (elemento, subconjunto que o contém). Cada elemento está em \(2^{n-1}\) subconjuntos, então há \(n \cdot 2^{n-1}\) pares; e um subconjunto de tamanho \(k\) contribui com \(k\) pares, então o total também é a soma dos tamanhos de todos os subconjuntos. As duas expressões são iguais, o que é uma identidade sobre as linhas do triângulo de Pascal.

## Quando recorrer a ela

A contagem dupla é o método a tentar quando uma questão pergunta quantos objetos têm uma propriedade e uma forma de agrupá-los é óbvia, enquanto a outra é o que faz a aritmética funcionar.

A contagem de apertos de mão é o exemplo padrão: \(n\) pessoas cada uma aperta \(n-1\) mãos, o que conta cada aperto de mão duas vezes, então há \(n(n-1)/2\) apertos de mão.
