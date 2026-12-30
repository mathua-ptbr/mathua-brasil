# Espaços métricos

Para falar de *proximidade* com total generalidade, os matemáticos reduzem a ideia de distância às suas propriedades essenciais.

## Definição e axiomas

Um **espaço métrico** é um conjunto \(X\) junto com uma função \(d: X \times X \to \mathbb{R}\), chamada de **métrica**, que associa uma distância \(d(x,y)\) a cada par de pontos e satisfaz quatro regras para todos \(x, y, z \in X\):

1. **Não negatividade:** \(d(x,y) \ge 0\).
2. **Identidade:** \(d(x,y) = 0\) se e somente se \(x = y\).
3. **Simetria:** \(d(x,y) = d(y,x)\).
4. **Desigualdade triangular:** \(d(x,z) \le d(x,y) + d(y,z)\).

## Exemplos

A reta real com a distância usual \(d(x,y)=|x-y|\) é um espaço métrico, e o plano com a distância euclidiana também é. Mas a definição é deliberadamente flexível: o mesmo conjunto pode carregar muitas métricas diferentes (métrica discreta, métrica do táxi), e os pontos não precisam ser números de forma alguma; cadeias de caracteres, funções ou imagens podem habitar um espaço métrico sempre que as distâncias se comportem de maneira sensata.

## Por que as métricas importam

Toda afirmação que você encontrará sobre limites, conjuntos abertos ou continuidade neste domínio é formulada puramente em termos da métrica, e é por isso que esses três axiomas sustentam tanto da análise e da topologia.
