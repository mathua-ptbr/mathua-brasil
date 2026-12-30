# A penalidade ridge

## O termo L2

A regressão ridge adiciona uma penalidade à perda:

\[
\lambda\sum_i w_i^2.
\]

A penalidade cresce com o quadrado de cada peso, então o passo de treinamento é puxado para pesos menores, e a intensidade \(\lambda\) decide o quanto. Um peso de 3 e 4 com \(\lambda = 2\) contribui com \(2(9 + 16) = 50\) para a perda.

A penalidade é adicionada à perda que está sendo minimizada, então ela compete com o ajuste aos dados em vez de substituí-lo.

## Por que encolher os pesos

Pesos grandes tornam um modelo sensível: uma pequena mudança em uma entrada desloca a saída por um longo caminho. Encolhê-los troca um pouco de acurácia de treinamento por um modelo que generaliza, que é a mesma troca sobre a qual toda a regularização trata.

O ridge nunca define um peso exatamente como zero, porque a inclinação da penalidade perto de zero é pequena. Essa é a diferença em relação ao lasso, cuja penalidade de valor absoluto tem um canto em zero e, portanto, seleciona características ao descartá-las.

## Ridge contra lasso

Para entradas correlacionadas, o ridge tende a compartilhar o peso entre elas, enquanto o lasso escolhe uma e descarta a outra. Qual é melhor depende de se a questão é quanto cada característica contribui ou quais características importam de fato.

Ambos são uma linha adicionada à perda, e ambos valem a pena ser testados antes de qualquer coisa mais complicada.
