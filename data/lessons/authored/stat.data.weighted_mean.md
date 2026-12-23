# Média ponderada

Uma média ponderada dá a cada observação uma participação no total que corresponde à sua importância. A nota final é o exemplo clássico: um trabalho que vale um décimo do curso não deve contar tanto quanto uma prova final que vale metade. A aritmética é uma soma de produtos dividida por uma soma de pesos, então o resultado continua sendo uma média, mas uma cujo centro é puxado em direção às observações que carregam mais peso.

## A média ponderada

Para valores \(x_1, x_2, \dots, x_n\) com pesos \(w_1, w_2, \dots, w_n\), a média ponderada é

\[
\bar{x}_w = \frac{\sum_{i=1}^{n} w_i x_i}{\sum_{i=1}^{n} w_i}.
\]

O numerador multiplica cada valor pelo seu peso, e o denominador soma os pesos. Se todos os pesos forem iguais a um, a fórmula se reduz à média comum. Se um peso for o dobro de outro, o primeiro valor contribui duas vezes mais para o numerador, e o denominador leva em conta essa contribuição extra.

Um peso é uma participação, não uma contagem. Dobrar todos os pesos deixa a média ponderada inalterada, porque tanto o numerador quanto o denominador dobram. É por isso que os pesos podem ser escritos como porcentagens, como pontos ou em qualquer outra escala positiva.

## Resolvendo para um peso ou valor desconhecido

A fórmula tem quatro tipos de quantidade: os valores, os pesos, o peso total e a média ponderada. Quando todos, exceto um valor, são conhecidos, o valor desconhecido é obtido a partir de uma equação linear. Multiplique a média ponderada desejada pelo peso total, subtraia as contribuições ponderadas dos valores conhecidos e divida pelo peso associado ao valor desconhecido.

Por exemplo, suponha que uma média ponderada de 85 seja exigida entre componentes com pesos 2, 3 e 5. Se os dois primeiros valores forem 78 e 85, o total ponderado conhecido é \(78 \times 2 + 85 \times 3 = 411\). O total desejado é \(85 \times 10 = 850\), então o último componente deve fornecer \(850 - 411 = 439\). Seu peso é 5, então o valor desconhecido é \(439/5 = 87,8\).

O mesmo rearranjo funciona para um peso desconhecido, mas nesse caso a incógnita aparece tanto no numerador quanto no denominador. Essa equação ainda é linear depois de multiplicar ambos os lados pelo peso total, e é por isso que um único peso desconhecido também pode ser recuperado exatamente.

## Médias ponderada e não ponderada comparadas

A média não ponderada trata cada observação como igualmente importante, enquanto a média ponderada segue os pesos. A diferença entre elas mede o quanto a ponderação deslocou o centro dos dados.

Se os valores maiores carregarem os pesos maiores, a média ponderada fica acima da média não ponderada. Se os valores maiores carregarem os pesos menores, a média ponderada fica abaixo dela. As duas médias coincidem quando os pesos são iguais ou quando os pesos não estão correlacionados com os valores.

Essa comparação é útil na prática. Uma média ponderada acima da média não ponderada indica que o esquema de avaliação valoriza os desempenhos mais fortes. Uma média ponderada abaixo dela indica que o esquema valoriza os mais fracos, o que vale a pena observar antes de uma nota ser publicada.
