# Coercividade e existência

Uma função é coerciva quando tende ao infinito à medida que seu argumento deixa qualquer região limitada. Coercividade mais continuidade garantem que um mínimo existe, porque uma sequência minimizante não pode escapar para o infinito. Sem isso, um ínfimo pode ser aproximado mas nunca atingido, e um método pode rodar indefinidamente em direção a um valor que não alcançará.

## Testando a coercividade

Para uma quadrática com matriz, a coercividade é a definição positiva, já que o termo quadrático domina o termo linear em todas as direções. Para um polinômio em uma variável, o grau dominante deve ser par e seu coeficiente positivo. Uma função que é constante ao longo de uma direção, como uma função linear, não é coerciva, porque não cresce nessa direção.

## Decidindo a existência

Continuidade e coercividade juntas implicam que existe um minimizador global. A continuidade sozinha fornece um ínfimo. Em um conjunto viável fechado e limitado, a continuidade sozinha é suficiente, porque o conjunto é compacto. A existência é, portanto, uma afirmação sobre a interação entre a função e o conjunto, e cada hipótese cobre uma maneira diferente pela qual uma sequência minimizante poderia falhar em convergir.

## Limitando uma sequência minimizante

A coercividade fornece um raio explícito além do qual a função excede qualquer nível escolhido. Se um ponto com valor abaixo desse nível é conhecido, o minimizador deve estar dentro da bola correspondente. Esse limite transforma uma busca infinita em uma busca limitada, e é o primeiro passo em muitos métodos globais. O limite é computável a partir da taxa de crescimento, não meramente existencial.

A existência é a hipótese por trás de escrever o mínimo em vez do ínfimo. A coercividade é a maneira usual de obtê-la em um domínio ilimitado, e também fornece o raio que torna uma busca finita.
