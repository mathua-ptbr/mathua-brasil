# O Princípio da Contração

**Princípio da contração:** uma contração de um espaço métrico completo tem exatamente um ponto fixo, e as iteradas a partir de qualquer ponto inicial convergem para ele.

## O enunciado

Uma aplicação de um espaço métrico nele mesmo é uma contração quando ela reduz toda distância por um fator fixo estritamente menor que um. O princípio da contração, também chamado de teorema do ponto fixo de Banach, afirma que uma contração de um espaço métrico completo tem exatamente um ponto fixo, e que a sequência de iteradas a partir de qualquer ponto inicial converge para ele. A demonstração mostra que as iteradas formam uma sequência de Cauchy, usando a completude para o limite e a contração para mostrar que as iteradas se aproximam, e então usa a contração mais uma vez para mostrar que o limite é o único ponto fixo.

## Erro e taxa

O princípio é construtivo: cada iterada está mais próxima do ponto fixo, e a distância até o ponto fixo é limitada pelo fator de contração sobre um menos o fator, vezes a distância entre as duas primeiras iteradas. A cota é uma estimativa geométrica, de modo que o erro decresce a uma taxa fixa por passo, o que é exatamente a convergência de primeira ordem. É por isso que o princípio não é apenas um teorema de existência, mas também a justificativa para a iteração de ponto fixo, um método numérico para resolver equações escritas na forma x igual à aplicação de x.

## Exemplo resolvido: uma contração afim

Para a aplicação afim que multiplica por uma fração e soma uma constante, o ponto fixo resolve a equação linear obtida ao igualar o valor à aplicação dele. Resolvendo, obtém-se a constante dividida por um menos a fração, que é o limite das iteradas a partir de qualquer ponto inicial. A fração tem valor absoluto menor que um, então a aplicação contrai, e a fórmula explícita é a forma fechada da estimativa geométrica do erro. Este é o exemplo completo mais simples do princípio.
