# Coeficiente Binomial


## Introdução

Dados dois números naturais não negativos \(k\) e \(n\), o coeficiente binomial indica o número de maneiras de combinar uma quantidade específica de elementos \(k\) a partir de um conjunto maior de \(n\) elementos, desconsiderando a ordem da seleção. É denotado pela notação \(n\) escolhe \(k\), e sua fórmula é:

\[ \binom{n}{k} = \begin{cases} \displaystyle\frac{n!}{k!\\,(n-k)!} & \text{se}\\,0 \leq k
 \leq n \\\\[6pt] 0 & \text{se}\,k > n \end{cases} \]

* \(n\) representa o número de elementos do conjunto.
* \(k\) indica o número de elementos a serem selecionados.
* \(n!\) e \((n-k)!\) são dois fatoriais.

Por exemplo, para determinar o valor do coeficiente binomial \( \large{4 \choose 2} \), contamos o número de pares que podem ser formados a partir de um conjunto de quatro elementos. Partindo de um conjunto genérico \(P=(p,q,r,s)\), o número de subconjuntos formados por dois elementos é seis, e são eles:

\[ (p,q) \quad (p,r) \quad (p,s) \quad (q,r) \quad (q,s) \quad (r,s) \]

Diferentemente das permutações, em que a ordem importa, os pares \((p,q)\) e \((q,p)\) descrevem a mesma seleção e são contados uma única vez. A expressão \( \frac{n!}{(n-k)!} \) conta as seleções ordenadas de \(k\) elementos de um conjunto de \(n\): como a ordem não importa, cada subconjunto não ordenado é contado \(k!\) vezes, uma para cada arranjo de seus elementos. Dividir por \(k!\) elimina a contagem dupla e resulta em:

\[ \binom{n}{k} = \frac{n!}{(n-k)!} \cdot \frac{1}{k!} = \frac{n!}{k!\\,(n-k)!} \]

> O coeficiente binomial aparece no teorema binomial, em que fornece os coeficientes de cada termo na expansão de \((a+b)^n\).

## Triângulo de Pascal

O triângulo de Pascal é um arranjo triangular de coeficientes binomiais, os coeficientes que aparecem na expansão do binômio \((a+b)\) elevado a uma potência inteira não negativa \(n\). A primeira linha contém apenas 1, e cada número das linhas seguintes é a soma dos dois números diretamente acima dele. Os elementos das extremidades de cada linha são sempre 1. Aqui estão as seis primeiras linhas:

\[
\begin{array}{c}
1  \\\\
1 \quad 1  \\\\
1 \quad 2 \quad 1  \\\\
1 \quad 3 \quad 3 \quad 1  \\\\
1 \quad 4 \quad 6 \quad 4 \quad 1  \\\\
1 \quad 5 \quad 10 \quad 10 \quad 5 \quad 1
\end{array}
\]


Cada elemento na linha \( n \) e coluna \( k \) corresponde ao coeficiente binomial. Por exemplo, o número em \( n = 4, k = 2 \) é:

\[
\binom {4}{2} = \frac{4!}{2!(4 - 2)!} = \frac{4!}{2!2!} = \frac{24}{4} = 6
\]

E, de fato, na quarta linha, o terceiro número é 6.


O Triângulo de Pascal satisfaz a relação de recorrência que decorre diretamente da construção do triângulo:

\[
\binom{n}{k} = \binom{n - 1}{k - 1} + \binom{n - 1}{k}
\]

## Propriedades fundamentais do coeficiente binomial

A propriedade das extremidades do coeficiente binomial expressa uma regra básica que aparece ao longo das bordas do triângulo de Pascal. Ela afirma que os coeficientes localizados nas duas extremidades de cada linha são sempre iguais a um:

\[
\binom{n}{0} = \binom{n}{n} = 1
\]

Para qualquer número natural \( n \), existe exatamente uma maneira possível de não escolher nenhum dos elementos disponíveis e, da mesma forma, apenas uma maneira de escolher todos eles.


A propriedade de simetria é observada ao selecionar um subconjunto de \(k\) elementos de um conjunto de \(n\) elementos, com o número de maneiras de fazer isso sempre igual ao número de maneiras de selecionar os \(n-k\) elementos restantes. Essa simetria se reflete na equivalência:

\[ \binom{n}{k} = \binom{n}{n-k} \]

Esse princípio de seleção simétrica não é apenas uma ideia teórica, mas uma ferramenta prática usada em diversas áreas. É particularmente útil na teoria das probabilidades, na combinatória e na estatística, em que ajuda a calcular probabilidades, contar possibilidades e analisar dados.


A propriedade aditiva do coeficiente binomial estabelece uma relação entre coeficientes binomiais consecutivos. Se considerarmos os coeficientes binomiais \( \large{n \choose k} \) e \( \large{{n \choose k+1}}\), então:

\[{n \choose k} + {n \choose k+1} = {n+1 \choose k+1} \]

Essa propriedade é fundamental em aplicações práticas, pois fornece uma maneira de calcular rapidamente o valor do próximo coeficiente binomial, conhecendo os anteriores. Ela se baseia na definição do coeficiente binomial e em sua relação recursiva, que permite expressar um coeficiente binomial em termos dos coeficientes binomiais anteriores.


A propriedade recursiva descreve como cada coeficiente binomial pode ser obtido a partir dos coeficientes da linha anterior do triângulo de Pascal. De acordo com essa relação, todo coeficiente é obtido como a soma dos dois elementos posicionados diretamente acima dele:

\[
\binom{n}{k} = \binom{n-1}{k-1} + \binom{n-1}{k}
\]

Essa regra fornece uma definição recursiva para o coeficiente binomial e explica a estrutura aditiva subjacente ao triângulo de Pascal.

## Identidades notáveis do coeficiente binomial

Além das propriedades centrais, o coeficiente binomial satisfaz uma série de identidades mais profundas que aparecem repetidamente na combinatória, na probabilidade e na análise. Cada uma delas reflete uma verdade estrutural sobre como a contagem funciona.

A identidade da soma da linha afirma que a soma de todos os coeficientes binomiais na
linha \( n \) do triângulo de Pascal é igual a \( 2^n \):

\[
\sum_{k=0}^{n} \binom{n}{k} = 2^n
\]

Uma maneira de ver por que isso é verdadeiro: considere um conjunto de \( n \) elementos. Cada elemento pode ser incluído em um subconjunto ou não, o que dá duas escolhas independentes por elemento. O número total de subconjuntos é, portanto, \( 2^n \), e como \( \binom{n}{k} \) conta os subconjuntos de exatamente \( k \) elementos, somar sobre todos os valores possíveis de \( k \) de 0 a \( n \) recupera a mesma contagem.


A identidade da soma alternada é uma parente próxima da soma da linha, mas com sinais alternados:

\[
\sum_{k=0}^{n} (-1)^k \binom{n}{k} = 0
\]

Isso decorre diretamente de calcular o teorema binomial em \( a = 1 \) e \( b = -1 \). O resultado reflete uma simetria entre subconjuntos de tamanho par e ímpar: para qualquer \( n \geq 1 \), há exatamente tantos subconjuntos de tamanho par de um conjunto de \( n \) elementos quantos de tamanho ímpar.


A identidade de Vandermonde descreve o que acontece quando duas seleções independentes são combinadas em uma única. Dados dois grupos disjuntos de \( m \) e \( n \) elementos, respectivamente, o número de maneiras de escolher \( r \) elementos do grupo combinado é igual a:

\[
\binom{m+n}{r} = \sum_{k=0}^{r} \binom{m}{k} \binom{n}{r-k}
\]

O raciocínio é direto: qualquer seleção de \( r \) elementos do grupo combinado deve retirar exatamente \( k \) elementos do primeiro grupo e \( r - k \) do segundo, para algum valor de \( k \) entre 0 e \( r \). Cada uma dessas divisões contribui com \( \binom{m}{k} \cdot \binom{n}{r-k} \) combinações, e somar sobre todos os valores válidos de \( k \) dá o total. Um caso especial particularmente útil surge quando \( m = n \) e \( r = n \):

\[
\binom{2n}{n} = \sum_{k=0}^{n} \binom{n}{k}^2
\]

Isso nos diz que o coeficiente binomial central, a entrada do meio da linha \( 2n \) do triângulo de Pascal, conta o número de maneiras de selecionar \( n \) elementos de um grupo de \( 2n \), o que sempre pode ser decomposto como escolher \( k \) de uma metade e \( n - k \) da outra.


A identidade da soma superior relaciona um coeficiente binomial a uma soma de coeficientes de linhas anteriores:

\[
\sum_{i=0}^{r} \binom{n+i}{i} = \binom{n+r+1}{r}
\]

O nome vem do formato que essa identidade traça no triângulo de Pascal: uma sequência diagonal de entradas cuja soma é igual a uma única entrada um passo à direita e um passo abaixo, lembrando a lâmina e o cabo de um taco de hóquei. Essa identidade é especialmente útil ao calcular contagens cumulativas que se acumulam linha a linha.

## Coeficiente binomial generalizado

A definição apresentada no início desta página exige que \( n \) e \( k \) sejam números naturais. Essa restrição, no entanto, não é tão rígida quanto parece. O fatorial no numerador pode ser substituído por um produto que faz sentido para qualquer número real \( \alpha \), o que leva ao coeficiente binomial generalizado:

\[
\binom{\alpha}{k} = \frac{\alpha(\alpha - 1)(\alpha - 2) \cdots (\alpha - k + 1)}{k!}
\]

em que \( \alpha \in \mathbb{R} \) e \( k \) permanece um número inteiro não negativo. Quando \( \alpha \) é um número natural e \( k \leq \alpha \), essa expressão se reduz ao coeficiente binomial padrão. Quando \( \alpha \) não é um número natural ou quando \( k > \alpha \), ela produz valores que não são mais inteiros, mas permanecem bem definidos. É essa generalização que permite ao teorema binomial
se estender além de expoentes inteiros. Para \( |x| < 1 \), Newton mostrou que:

\[
(1 + x)^{\alpha} = \sum_{k=0}^{\infty} \binom{\alpha}{k} x^k
\]

Diferentemente do teorema binomial padrão, essa soma não termina e é uma série infinita. Dois casos merecem destaque. Tomar \( \alpha = -1 \) recupera a série geométrica:

\[
\frac{1}{1+x} = \sum_{k=0}^{\infty} (-1)^k x^k
\]

Tomar \( \alpha = \tfrac{1}{2} \) produz a expansão de \( \sqrt{1+x} \):

\[
\sqrt{1+x} = 1 + \frac{1}{2}x - \frac{1}{8}x^2 + \frac{1}{16}x^3 - \cdots
\]

uma aproximação usada rotineiramente na física e na engenharia quando \( x \) é pequeno. Em ambos os casos, os coeficientes são calculados diretamente a partir do coeficiente binomial generalizado (a mesma fórmula, com \( \alpha \) não mais restrito a um número inteiro).

## Exemplo 1

Uma equipe de pesquisa é formada por 7 cientistas e 8 engenheiros. De quantas maneiras podemos formar um grupo de trabalho composto por 3 cientistas e 4 engenheiros? Para formar o grupo, devemos selecionar de forma independente 3 cientistas entre 7 e 4 engenheiros entre 8. Como as duas seleções são independentes, o número total de combinações possíveis é dado por:

\[
N = \binom{7}{3} \times \binom{8}{4}
\]

Agora, calcule cada termo:

\[
\binom{7}{3} = \frac{7 \times 6 \times 5}{3 \times 2 \times 1} = 35
\]

\[
\binom{8}{4} = \frac{8 \times 7 \times 6 \times 5}{4 \times 3 \times 2 \times 1} = 70
\]

Portanto, combinando as seleções possíveis de cientistas e engenheiros, obtemos:

\[
N = 35 \times 70 = 2450
\]

>Isso significa que, com base em nosso grupo de cientistas e engenheiros, podemos formar 2.450 equipes de trabalho distintas compostas por 3 cientistas e 4 engenheiros.

## Exemplo 2

Consideremos agora a mesma situação descrita no Exemplo 1, mas com uma condição adicional: se 2 engenheiros têm uma desavença e não podem ser designados para o mesmo grupo, quantas combinações válidas podem ser formadas? Já sabemos que o número total de grupos possíveis, sem qualquer restrição, é 2450.

Agora, devemos excluir os grupos que incluem os dois engenheiros que não podem trabalhar juntos. Se ambos os engenheiros em conflito forem incluídos no mesmo grupo, já escolhemos 2 engenheiros específicos, então só precisamos selecionar os 2 engenheiros restantes entre os outros 6:

\[
\binom{6}{2}
\]

Ao mesmo tempo, ainda precisamos selecionar 3 cientistas entre os 7 disponíveis:

\[
\binom{7}{3}
\]

O número de grupos inválidos que contêm ambos os engenheiros em conflito é, portanto:

\[
N_{\text{inválidos}} = \binom{7}{3} \times \binom{6}{2}
\]

Substituindo os valores, temos:

\[
\binom{7}{3} = 35 \qquad \binom{6}{2} = 15
\]

\[
N_{\text{inválidos}} = 35 \times 15 = 525
\]

Por fim, subtraia esses casos inválidos do total para encontrar o número de combinações válidas:

\[
N_{\text{válidos}} = N_{\text{total}} - N_{\text{inválidos}} = 2450 - 525 = 1925
\]

Há 1.925 combinações válidas se os dois engenheiros em conflito não puderem ser designados para o mesmo grupo.

## Recursão

O coeficiente binomial tem uma estrutura recursiva natural: para contar as maneiras de escolher \( k \) elementos entre \( n \), basta conhecer as respostas de duas versões menores do mesmo problema.

\[ \binom{n}{k} = \binom{n-1}{k-1} + \binom{n-1}{k} \]

O raciocínio é combinatório. Fixe um elemento do conjunto, chame-o de \( x \). Todo subconjunto de tamanho \( k \) ou contém \( x \) ou não contém. Se contém, os \( k-1 \) elementos restantes devem ser escolhidos entre os outros \( n-1 \), o que dá \( \binom{n-1}{k-1} \). Se não contém, todos os \( k \) elementos vêm dos \( n-1 \) restantes, o que dá \( \binom{n-1}{k} \). Os dois casos são mutuamente exclusivos e, juntos, cobrem todas as possibilidades. Por exemplo:

\[ \binom{3}{2} = \binom{2}{1} + \binom{2}{2} = 2 + 1 = 3 \]

O que torna essa identidade particularmente útil na computação é que a recursão não é imposta ao problema de fora: ela já está na própria matemática. Uma função recursiva não faz nada além de seguir essa estrutura diretamente, reduzindo cada chamada a duas chamadas menores até atingir os casos base:

\[
\binom{n}{0} = \binom{n}{n} = 1
\]

> Observe que a recursão recalcula os mesmos valores várias vezes. O custo computacional cresce rapidamente com \( n, \) um problema que a memoização resolve armazenando os resultados intermediários à medida que são calculados. Esse compromisso entre simplicidade e eficiência é explorado em profundidade na análise da notação Big O.

## Fundamentos da distribuição binomial

O coeficiente binomial fornece a base para a distribuição binomial, que descreve a probabilidade de obter um número específico de sucessos em um número fixo de tentativas independentes. Se cada tentativa tem apenas dois resultados possíveis, sucesso com probabilidade \( p \) e fracasso com probabilidade \( q = 1 - p \), a probabilidade de observar exatamente \( x \) sucessos em \( n \) tentativas é dada por:

\[
b(x; n, p) = \binom{n}{x} p^{x} q^{n - x}
\]

Essa expressão combina o coeficiente binomial, que conta o número de maneiras pelas quais \( x \) sucessos podem ser distribuídos ao longo de \( n \) tentativas, e o fator \( p^x q^{n-x} \), que mede a probabilidade de qualquer um desses arranjos. Fixando \( n \) e \( p \), e deixando \( x \) variar de 0 a \( n \), obtém-se a distribuição completa, com cada resultado ponderado pelo número de maneiras pelas quais ele pode ocorrer.
