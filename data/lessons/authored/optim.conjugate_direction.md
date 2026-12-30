# Direções conjugadas

Duas direções são conjugadas em relação a uma matriz quando seu produto interno ponderado pela matriz é zero. Para uma forma quadrática, avançar exatamente ao longo de cada uma de um conjunto de direções conjugadas atinge o minimizador em, no máximo, tantos passos quantas forem as variáveis. A construção transforma um problema acoplado em minimizações unidimensionais independentes.

## Testando a conjugação

Multiplique uma direção pela matriz, calcule o produto interno com a outra e verifique que o resultado é zero. Para uma matriz diagonal, as direções conjugadas são os eixos coordenados. Para uma matriz geral, elas são enviesadas. O teste consiste em um produto matriz-vetor e um produto interno, o que torna fácil verificar um conjunto proposto.

## Construindo uma direção conjugada

Dada uma direção e o gradiente no novo ponto, uma combinação das duas pode ser tornada conjugada à direção anterior escolhendo-se um escalar. O escalar é a razão entre o produto interno ponderado pela matriz do novo gradiente e o da direção anterior. Repetir isso constrói um conjunto completo sem nunca fatorar a matriz.

## Contando os passos exatos

Para uma forma quadrática em n variáveis, n direções conjugadas bastam para atingir o minimizador exato, porque o erro é expresso em uma base cujas componentes o método elimina uma a uma. Em aritmética exata, a contagem é n, e o arredondamento a torna ligeiramente maior na prática. Essa terminação finita é a propriedade que falta à descida do gradiente.

As direções conjugadas são a ideia por trás dos métodos de gradiente conjugado. Elas mostram como uma forma quadrática pode ser resolvida em um número finito de passos baratos quando as direções são bem escolhidas.
