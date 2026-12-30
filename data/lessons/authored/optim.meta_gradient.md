# Meta-gradientes

Um meta-gradiente é a derivada de um resultado de treinamento em relação a um parâmetro do procedimento de treinamento. Ele responde como o modelo final mudaria se uma inicialização ou um tamanho de passo mudasse.

## Os dois níveis

O nível interno executa um algoritmo de treinamento por um número fixo de passos. O nível externo mede o modelo resultante em um conjunto de validação e pede a derivada em relação aos parâmetros do procedimento.

## A passagem reversa

A derivada externa é calculada diferenciando-se através dos passos internos, seja por desenrolamento (unrolling), seja pelo teorema da função implícita na solução interna. O desenrolamento é exato para uma execução truncada e custoso em memória.

## O uso

Os meta-gradientes ajustam taxas de aprendizado, inicializações e pesos de perda, e estão na base da adaptação com poucos exemplos (few-shot). Seu limite prático é a variância, porque uma derivada através de muitos passos estocásticos é ruidosa.

Para verificar seu entendimento, execute o treinamento interno, faça o desenrolamento ou use a forma implícita e ajuste as taxas de aprendizado.

Um meta-gradiente é um gradiente através de um processo de aprendizado, e seu custo é a memória ou a aproximação usada para atravessar o laço interno.
