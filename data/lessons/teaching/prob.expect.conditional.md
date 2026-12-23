# Esperança Condicional

**Esperança condicional:** a média de $X$ calculada dentro da fatia em que $Y$ assume um dado valor, $E[X \mid Y = y] = \sum_x x \, p(x \mid y)$.

## Condicionar a um valor

Condicionar fixa o valor de $Y$ e transforma a lei conjunta na lei condicional $p(x \mid y) = p(x, y)/p_Y(y)$. A média condicional é, então, a média ponderada de $X$ dentro dessa fatia, usando as massas condicionais como pesos. Ela informa o centro da fatia, e não o da distribuição inteira.

## Resolvido: uma coluna da tabela

Uma função de massa conjunta sobre os quatro pares de zero a um é proporcional aos pesos um, um, três e um. Condicionar a $Y$ igual a zero deixa os pares com pesos um e três, de modo que $X$ é um com probabilidade condicional $3/(1 + 3) = 0,75$ e a média condicional é 0,75. Condicionar ao outro valor usaria os outros dois pesos.

## Uma função da variável de condicionamento

A esperança condicional $E[X \mid Y]$ é ela própria uma variável aleatória, pois depende do valor que $Y$ acaba assumindo. Lê-la como uma função de $Y$ é o que permite tomar a sua própria média, e esse é o passo por trás da lei da esperança total. Condicionar é, portanto, uma operação sobre a distribuição inteira, e não sobre um único número.
