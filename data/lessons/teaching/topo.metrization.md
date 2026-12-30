# Teorema da Metrização de Urysohn

**Metrização de Urysohn:** Todo espaço de Hausdorff regular com base enumerável é metrizável. Três hipóteses topológicas garantem uma métrica compatível; em particular, Hausdorff compacto mais base enumerável implica metrizável.

## Exemplo resolvido: o intervalo é metrizável

Verifique se [0, 1] satisfaz as três hipóteses:

1. Hausdorff: pontos distintos se separam por subintervalos disjuntos.
2. Regular: um ponto e um conjunto fechado disjunto se separam encolhendo intervalos em torno de cada um.
3. Base enumerável: intervalos com extremos racionais formam uma base enumerável.

Logo [0, 1] satisfaz as três hipóteses, e a métrica usual do valor absoluto é a compatível.

## Exemplo resolvido: imersão no espaço de Hilbert

Veja de onde vem a métrica para um $X$ geral:

1. A regularidade mais a enumerabilidade produzem uma quantidade enumerável de funções de Urysohn $f_n:X\to[0, 1]$.
2. Reúna-as em $F(x)=(f_1(x), f_2(x)/2, \dots)$ com imagem no cubo de Hilbert.
3. $F$ é uma imersão, e o cubo é métrico, então $X$ herda uma métrica dele.

Assim, a base enumerável mais a regularidade constroem a imersão, e a métrica é puxada de volta do cubo ambiente.

## Quando a metrizabilidade falha

Teste a reta de Sorgenfrey (topologia do limite inferior):

1. Ela é regular e Hausdorff: intervalos semiabertos separam pontos de conjuntos fechados.
2. Mas não tem base enumerável: cada $[x, x+e)$ força uma quantidade não enumerável de abertos básicos distintos.
3. Portanto o pacote das três hipóteses se rompe, e de fato nenhuma métrica gera essa topologia.

Logo a base enumerável é essencial: sem ela, a regularidade mais Hausdorff não conseguem produzir uma métrica.
