# Martingais

**Martingal:** uma sequência cujo próximo valor, dado todo o passado, tem esperança condicional igual ao valor presente, o modelo matemático de um jogo justo.

## A propriedade da média condicional

Para um martingal, a melhor previsão de amanhã, dado tudo o que se conhece hoje, é o valor de hoje. Tomar as esperanças da identidade que o define mostra que a média é constante ao longo do tempo, de modo que um martingal não tem tendência (drift). Este é o sentido preciso no qual um jogo justo não oferece vantagem.

## Exemplos

Uma caminhada aleatória simétrica é um martingal, porque cada passo tem média zero. O quadrado de uma caminhada simétrica não é, mas subtrair o número de passos restaura a propriedade, já que o segundo momento cresce exatamente de forma linear. Construir um martingal a partir de um processo costuma ser o primeiro passo para provar um teorema de limite sobre ele.

## Parada opcional

O teorema da parada opcional diz que parar um martingal em um instante aleatório adequado não altera sua média. As condições importam: sem limitação ou integrabilidade, a conclusão pode falhar, e é por isso que o teorema é uma fonte comum de erros. Sistemas de apostas que parecem lucrativos geralmente violam exatamente essas condições.
