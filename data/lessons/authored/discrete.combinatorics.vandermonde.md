# Identidade de Vandermonde

## Uma soma de produtos

Escolher \(r\) itens de dois grupos de tamanhos \(a\) e \(b\) pode ser feito dividindo a escolha de acordo com quantos vêm do primeiro grupo:

\[\binom{a+b}{r} = \sum_{i=0}^{r} \binom{a}{i}\binom{b}{r-i}.\]

Cada termo escolhe \(i\) do primeiro grupo e os \(r-i\) restantes do segundo, e os termos são disjuntos porque diferem em \(i\), então eles se somam.

## Calculando a soma

A identidade transforma uma convolução de duas linhas do triângulo de Pascal em um único coeficiente. Para \(a = 3\), \(b = 4\) e \(r = 2\), a soma é \(\binom{7}{2} = 21\), o que é mais rápido do que somar os quatro produtos.

Quando um índice cai fora do seu intervalo, o coeficiente correspondente é zero, o que faz com que a soma percorra apenas os pares que fazem sentido.

## Onde ela aparece

A identidade diz que as linhas do triângulo de Pascal se convolvem em linhas posteriores, e ela está por trás da convolução de duas funções geradoras: os coeficientes de um produto são somas de produtos dos coeficientes das duas sequências.

Reconhecer uma convolução de coeficientes binomiais costuma ser mais rápido do que expandi-la termo a termo.
