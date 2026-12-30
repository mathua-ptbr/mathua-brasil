# Convergência em Espaços Métricos

**Convergência:** uma sequência tende a um ponto quando a distância até ele pode ser tornada arbitrariamente pequena a partir de certo índice; o limite de uma sequência convergente é único em um espaço métrico.

## A definição e a unicidade

Uma sequência em um espaço métrico converge para um ponto quando, para todo épsilon positivo, existe um índice a partir do qual a distância do termo até esse ponto é menor que épsilon. A definição é a condição épsilon da reta com o valor absoluto substituído pela métrica. Uma sequência tem no máximo um limite, pois dois limites distintos teriam bolas disjuntas em torno de si, e um termo suficientemente adiante teria de estar em ambas. A unicidade usa o fato de que pontos distintos em um espaço métrico são separados por uma distância positiva.

## Sequências de Cauchy

Uma sequência é de Cauchy quando seus próprios termos acabam ficando e permanecendo arbitrariamente próximos uns dos outros, sem que se mencione um limite. Toda sequência convergente é de Cauchy, pois dois termos posteriores estão cada um próximo do limite e, portanto, próximos entre si. A recíproca exige completude: uma sequência de Cauchy não precisa convergir em um espaço métrico geral, e os racionais, com uma sequência de Cauchy que se aproxima da raiz quadrada de dois, são o exemplo padrão. A distinção entre Cauchy e convergente é exatamente a distinção entre um espaço e seu completamento.

## Subsequências e limitação

Uma sequência convergente é limitada, pois sua cauda está contida em uma bola e apenas finitos termos ficam fora dela. Toda subsequência de uma sequência convergente converge para o mesmo limite, pois os índices de uma subsequência acabam ultrapassando qualquer limiar. Essas propriedades de transferência fazem a teoria dos espaços métricos coincidir com a teoria na reta sempre que apenas a métrica é usada, e são as razões pelas quais as definições abstratas foram escolhidas com essa forma.
