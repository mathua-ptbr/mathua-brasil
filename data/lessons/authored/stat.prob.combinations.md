# Contagem de seleções não ordenadas

Uma combinação conta os subconjuntos de um dado tamanho retirados de um conjunto maior, de modo que duas seleções que diferem apenas na ordem são contadas uma única vez.

## A ordem não importa

Uma mão de cartas é o caso padrão. As cinco cartas distribuídas formam a mesma mão qualquer que seja a ordem em que chegam, então a contagem não deve ser multiplicada pelas ordens. Escolher 3 de 7 livros para uma bolsa dá 35 seleções em vez das 210 sequências ordenadas, porque cada seleção tem \(3! = 6\) ordens.

## Dividindo pelas ordenações

A fórmula é \(\binom{n}{r} = n!/(r!(n-r)!)\). O numerador conta as seleções ordenadas e o denominador divide pelas r! ordens dentro de uma seleção e pelas \((n-r)!\) ordens dos objetos deixados de fora. Para \(n=7\) e \(r=3\) o valor é \(5040/(6 \times 24) = 35\). A linha 7 do triângulo de Pascal é 1, 7, 21, 35, 35, 21, 7, 1.

## Uma contagem resolvida

Uma loteria sorteia 6 números entre 50 sem considerar a ordem. O número de bilhetes é \(\binom{50}{6} = 50!/(6! \times 44!)\), que é igual a 15.890.700, então um único bilhete tem probabilidade de um em 15.890.700. Um sorteio ordenado daria \(50 \times 49 \times \cdots \times 45\), maior por um fator de 720.

A fórmula é pequena, mas a aritmética não é; o hábito seguro é escrever primeiro o produto decrescente e dividir pelo fatorial depois.
