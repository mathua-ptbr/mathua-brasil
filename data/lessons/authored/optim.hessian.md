# A matriz hessiana

A matriz hessiana reúne todas as derivadas parciais de segunda ordem em uma matriz simétrica. Sua diagonal contém a curvatura ao longo de cada coordenada e suas entradas fora da diagonal contêm a curvatura mista. Quase toda afirmação de segunda ordem sobre um objetivo multivariado é uma afirmação sobre essa matriz, e não sobre suas entradas uma a uma.

## Construindo a matriz

Derive uma vez em relação a cada variável para obter o gradiente e, em seguida, derive cada componente do gradiente em relação a cada variável. A entrada na linha i e coluna j é a derivada em relação à variável i e depois à variável j. A simetria decorre da igualdade das derivadas parciais mistas quando as derivadas de segunda ordem são contínuas, de modo que só é preciso calcular o triângulo superior.

## Calculando em um ponto

As entradas são funções, e a matriz hessiana em um ponto é a matriz numérica obtida substituindo o ponto em cada entrada. Dois pontos da mesma função podem ter matrizes hessianas com definição de sinal diferente, e é por isso que uma afirmação sobre curvatura sempre nomeia um ponto. Calcular primeiro e inspecionar depois mantém a álgebra separada da classificação.

## Testando a definição positiva

Uma matriz simétrica é positiva definida quando todos os autovalores são positivos, equivalentemente quando todos os menores principais líderes são positivos. Em duas variáveis, o determinante e a entrada superior esquerda bastam. A definição positiva semidefinida permite autovalores nulos e exige verificar todos os menores principais, não apenas os líderes. Esse teste é o que transforma uma matriz hessiana em uma conclusão sobre convexidade ou sobre um mínimo.

A matriz hessiana é o objeto que os métodos de segunda ordem leem, montam e aproximam. Uma construção correta somada a um teste de definição de sinal responde à maioria das perguntas sobre curvatura em uma única passagem.
