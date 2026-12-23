# Combinações lineares


## Definição

Em álgebra linear, uma combinação linear é a operação fundamental que relaciona vetores entre si dentro de uma dada coleção. Cada vetor é multiplicado por um coeficiente real, e os vetores escalonados são então somados para produzir um novo vetor. Por mais simples que seja essa construção, ela gera os conceitos centrais da matéria: gerador, independência linear, posto e dimensão. Ela também dá origem aos objetos geométricos que estruturam \( \mathbb{R}^n \), incluindo retas, planos e subespaços de dimensões maiores. Seja \( V = \mathbb{R}^n \) e considere uma coleção finita de vetores:

\[
v_1, v_2, \dots, v_k \in \mathbb{R}^n
\]

Uma combinação linear desses vetores é qualquer vetor da forma:

\[
c_1 v_1 + c_2 v_2 + \dots + c_k v_k
\]

em que \(c_1, c_2, \dots, c_k \in \mathbb{R} \) são escalares reais. Cada vetor \( v_i \) é multiplicado por um coeficiente escalar \( c_i \), e os vetores escalonados resultantes são então somados. Os escalares determinam quão fortemente cada vetor contribui para o resultado final. Embora a definição seja elementar, ela captura o mecanismo fundamental pelo qual os vetores interagem dentro de \( \mathbb{R}^n \).

![Paralelogramo da adição de vetores](svg/vector-addition.svg)


Uma combinação linear carrega um significado geométrico concreto. Considere dois vetores \( v, w \in \mathbb{R}^n \). Ao formar expressões do tipo:

\[
a v + b w
\]

com \( a, b \in \mathbb{R} \), permitimos que cada vetor seja multiplicado independentemente e depois combinado por meio da adição de vetores. Variar os coeficientes \( a \) e \( b \) produz toda uma coleção de vetores, todos obtidos a partir dos mesmos dois blocos de construção.

+ Se os vetores \( v \) e \( w \) não são múltiplos escalares um do outro, essas combinações varrem um plano que passa pela origem. Todo ponto desse plano pode ser alcançado por uma escolha adequada dos coeficientes.
+ Se, por outro lado, os dois vetores são colineares, todas as combinações lineares colapsam sobre uma única reta que passa pela origem, já que um vetor pode ser expresso em termos do outro.

> Dessa forma, as combinações lineares geram naturalmente objetos geométricos como retas e planos e, mais geralmente, subconjuntos de \( \mathbb{R}^n \) que exibem uma estrutura linear. A dimensão do objeto obtido depende inteiramente de como os vetores se relacionam entre si e de se eles contribuem com direções genuinamente independentes.

## Representação em coordenadas

Para entender de modo mais concreto como as combinações lineares operam, é útil expressar tudo em coordenadas. Como os vetores em \( \mathbb{R}^n \) são representados como \( n \)-uplas ordenadas de números reais, toda operação com vetores pode ser descrita componente a componente. Suponha que cada vetor \( v_i \in \mathbb{R}^n \) tenha componentes:

\[
v_i =
\begin{pmatrix}
v_{i1} \\\\
v_{i2} \\\\
\vdots \\\\
v_{in}
\end{pmatrix}
\]

Quando formamos uma combinação linear desses vetores, a operação se desenrola coordenada a coordenada. De fato, obtemos:

\[
c_1 v_1 + \dots + c_k v_k
=
\begin{pmatrix}
c_1 v_{11} + \dots + c_k v_{k1} \\\\
c_1 v_{12} + \dots + c_k v_{k2} \\\\
\vdots \\\\
c_1 v_{1n} + \dots + c_k v_{kn}
\end{pmatrix}
\]

Cada entrada do vetor resultante é, portanto, uma combinação linear de números reais extraídos das entradas correspondentes dos vetores originais. Em outras palavras, a multiplicação por escalar e a adição de vetores são realizadas independentemente em cada coordenada. Essa descrição explícita confirma que o conceito de combinação linear é totalmente compatível com a estrutura de coordenadas de \( \mathbb{R}^n \). A operação global de combinar vetores se reduz à aritmética familiar feita entrada por entrada.

## Interpretação matriz–vetor

A relação entre combinações lineares e matrizes fica especialmente clara quando olhamos a multiplicação matriz–vetor mais de perto. Considere uma matriz cujas colunas são os vetores \( v_1, \dots, v_k \):

\[
A =
\begin{pmatrix}
| & | & & | \\\\
v_1 & v_2 & \dots & v_k \\\\
| & | & & |
\end{pmatrix}
\]

Agora tome um vetor de escalares:

\[
c =
\begin{pmatrix}
c_1 \\\\
c_2 \\\\
\vdots \\\\
c_k
\end{pmatrix}
\]

Quando calculamos o produto \( A c \), o que acontece é notavelmente simples: cada coluna de \( A \) é multiplicada pela entrada correspondente de \( c \), e os vetores resultantes são somados. Escrevendo isso explicitamente, obtemos:

\[
A c = c_1 v_1 + c_2 v_2 + \dots + c_k v_k
\]

Em outras palavras, multiplicar uma matriz por um vetor não é nada mais do que formar uma combinação linear de suas colunas. As entradas do vetor \( c \) desempenham o papel de coeficientes que determinam quão fortemente cada coluna contribui para o resultado.

> Visto dessa perspectiva, a multiplicação de matrizes não é apenas uma regra computacional envolvendo linhas e colunas. É uma maneira estruturada de montar vetores a partir de blocos de construção mais simples, e todo produto matriz–vetor pode ser entendido como uma combinação linear controlada das colunas da matriz.

## Sistemas lineares e solubilidade

Voltemos agora a um dos objetos centrais da álgebra linear: um sistema linear escrito na forma matricial:

\[
A x = b
\]

Essa equação representa uma maneira compacta de escrever várias equações lineares de uma só vez. No entanto, uma vez que interpretamos a multiplicação matriz–vetor como uma combinação linear de colunas, o significado do sistema fica muito mais claro. Suponha que as colunas de \( A \) sejam os vetores \( v_1, \dots, v_k \). Expandindo o produto \( A x \) de acordo com a definição de multiplicação de matrizes, obtemos:

\[
x_1 v_1 + x_2 v_2 + \dots + x_k v_k = b
\]

Visto dessa maneira, resolver o sistema não significa primordialmente manipular equações. Significa procurar escalares \( x_1, \dots, x_k \) que combinem as colunas de \( A \) para produzir o vetor \( b \). O problema da solubilidade adquire, portanto, uma interpretação geométrica. A questão deixa de ser apenas algébrica. Ela se torna: o vetor \( b \) pode ser montado a partir das colunas de \( A \)? Em outras palavras, \( b \) pertence ao conjunto de todas as combinações lineares geradas por esses vetores?

+ Se tais escalares existem, o sistema tem pelo menos uma solução.
+ Se nenhuma combinação desse tipo é possível, o sistema é inconsistente.

A estrutura do conjunto solução é, assim, determinada inteiramente por como o vetor \( b \) se relaciona com o espaço gerado pelas colunas de \( A \).

## Gerador

Uma vez estabelecida a noção de combinação linear, surge uma pergunta natural: dada uma coleção finita de vetores, qual é a totalidade dos vetores que podem ser produzidos multiplicando-os e somando-os de todas as maneiras possíveis? O conjunto de todas as combinações lineares de \( v_1, \dots, v_k \) é chamado de gerador deles:

\[
\operatorname{span}(v_1, \dots, v_k)
=
\{ \sum_{i=1}^k c_i v_i \mid c_i \in \mathbb{R} \}
\]

Em outras palavras, o gerador consiste em todo vetor que pode ser construído a partir de \( v_1, \dots, v_k \) usando as operações de multiplicação por escalar e adição de vetores. Ele representa toda a região de \( \mathbb{R}^n \) que se torna acessível uma vez que esses vetores são tomados como blocos de construção.


Por construção, o gerador é fechado sob adição e multiplicação por escalar. Se dois vetores pertencem ao gerador, qualquer combinação linear deles também pertence ao gerador. Por essa razão, o gerador não é apenas um subconjunto de \( \mathbb{R}^n \), mas um subespaço de \( \mathbb{R}^n \). Do ponto de vista geométrico, temos:

- Um único vetor não nulo gera uma reta que passa pela origem.
- Dois vetores que não são colineares geram um plano que passa pela origem.
- Três vetores, desde que introduzam direções independentes, podem gerar um subespaço tridimensional.


A descrição geométrica acima sugere que o gerador se comporta como uma região plana que passa pela origem. Essa intuição pode ser tornada precisa verificando que o gerador satisfaz as propriedades que definem um subespaço de \( \mathbb{R}^n \). Primeiro, o vetor nulo pertence ao gerador. De fato, escolhendo todos os coeficientes iguais a zero, obtemos:

\[
0 = 0 v_1 + 0 v_2 + \dots + 0 v_k
\]

Logo:

\[
0 \in \operatorname{span}(v_1, \dots, v_k)
\]

Segundo, o gerador é fechado sob combinações lineares. Sejam:

\[
u = \sum_{i=1}^{k} a_i v_i
\quad
w = \sum_{i=1}^{k} b_i v_i
\]

dois vetores arbitrários em \( \operatorname{span}(v_1, \dots, v_k) \), e sejam \( \alpha, \beta \in \mathbb{R} \). Então:

\[
\begin{align}
\alpha u + \beta w &= \alpha \sum_{i=1}^{k} a_i v_i + \beta \sum_{i=1}^{k} b_i v_i \\\\[6pt]
&= \sum_{i=1}^{k} (\alpha a_i+\beta b_i) v_i
\end{align}
\]

Como os coeficientes \( \alpha a_i + \beta b_i \) são números reais, o vetor resultante é novamente uma combinação linear de \( v_1, \dots, v_k \). Portanto:

\[
\alpha u + \beta w \in \operatorname{span}(v_1, \dots, v_k)
\]

Essas propriedades mostram que o gerador não é meramente um subconjunto de \( \mathbb{R}^n \), mas um subespaço: ele contém o vetor nulo e é fechado sob adição e multiplicação por escalar.

## Exemplo

Vejamos agora como o conceito de gerador funciona na prática. Quando dizemos que um vetor pertence ao gerador de outros vetores, estamos afirmando que ele pode ser construído como uma combinação linear deles. Em termos concretos, isso significa que devem existir coeficientes escalares adequados que, aplicados aos vetores dados e somados, reproduzam o vetor-alvo. Testar se um vetor está em um gerador equivale, portanto, a resolver um sistema linear. Vamos tornar essa ideia explícita por meio de um cálculo direto.

Considere os vetores em \( \mathbb{R}^3 \):

\[
v_1 =
\begin{pmatrix}
1 \\\
2 \\\
1
\end{pmatrix}
\quad
v_2 =
\begin{pmatrix}
0 \\\
1 \\\
1
\end{pmatrix}
\]

Perguntamos se o vetor:

\[
b =
\begin{pmatrix}
3 \\\\
7 \\\\
5
\end{pmatrix}
\]

pertence a \( \operatorname{span}(v_1, v_2) \). Para responder a essa pergunta, devemos determinar se existem escalares \( c_1, c_2 \in \mathbb{R} \) tais que:

\[
c_1 v_1 + c_2 v_2 = b
\]

Escrevendo a combinação linear explicitamente, obtemos:

\[
c_1
\begin{pmatrix}
1 \\\\
2 \\\\
1
\end{pmatrix}
+
c_2
\begin{pmatrix}
0 \\\\
1 \\\\
1
\end{pmatrix}
=
\begin{pmatrix}
3 \\\\
7 \\\\
5
\end{pmatrix}
\]

Igualando as componentes, obtemos o sistema:

\[
\begin{cases}
c_1 = 3 \\\\
2c_1 + c_2 = 7 \\\\
c_1 + c_2 = 5
\end{cases}
\]

Da primeira equação obtemos \( c_1 = 3 \). Substituindo na segunda equação, vem:

\[
2(3) + c_2 = 7 \quad \rightarrow \quad c_2 = 1
\]

No entanto, verificando a terceira equação:

\[
3 + 1 = 4 \neq 5
\]

O sistema é inconsistente. Portanto, nenhum escalar \( c_1, c_2 \) produz o vetor \( b \), e concluímos que \( b \notin \operatorname{span}(v_1, v_2)\).


Considere agora, em vez disso:

\[
b =
\begin{pmatrix}
3 \\\\
7 \\\\
4
\end{pmatrix}
\]

Repetindo o mesmo cálculo, obtemos:

\[
\begin{cases}
c_1 = 3 \\\\
2c_1 + c_2 = 7 \\\\
c_1 + c_2 = 4
\end{cases}
\]

Substituindo \( c_1 = 3 \) na segunda equação, obtemos \( c_2 = 1 \), e a terceira equação se torna:

\[
3 + 1 = 4
\]

que é satisfeita. Logo:

\[
b =
3 v_1 + 1 v_2
\]

e, portanto, \(b \in \operatorname{span}(v_1, v_2)\)

Esse exemplo simples mostra concretamente que pertencer a um gerador não é uma propriedade abstrata, mas uma condição de solubilidade: um vetor está no gerador de vetores dados se, e somente se, um sistema linear correspondente admite solução.

## Unicidade da representação

Suponha que um vetor \( b \) possa ser escrito como uma combinação linear dos vetores \( v_1, \dots, v_k \), isto é:

\[
b = c_1 v_1 + \dots + c_k v_k
\]

Nesse ponto, surge uma pergunta natural. Uma vez encontrada tal representação, os coeficientes \( c_1, \dots, c_k \) ficam determinados de modo único? Ou poderiam existir escolhas diferentes de escalares produzindo o mesmo vetor \( b \)? Para investigar isso, imagine que duas famílias distintas de escalares levem ao mesmo vetor. Subtraindo as duas representações, obteríamos uma expressão da forma

\[
c_1 v_1 + \dots + c_k v_k = 0
\]

em que nem todos os coeficientes são nulos. A existência de tal relação significa que o próprio vetor nulo pode ser obtido como uma combinação linear não trivial dos vetores \( v_1, \dots, v_k \). Essa situação tem uma consequência estrutural importante. Se uma combinação não trivial dos vetores resulta no vetor nulo, então pelo menos um dos vetores pode ser expresso como combinação linear dos outros. Nesse caso, a representação original de \( b \) não precisa ser única: escolhas diferentes de coeficientes podem levar ao mesmo vetor.

> A questão da unicidade está, portanto, ligada à existência de relações lineares não triviais entre os vetores. Quando tal relação não existe, isto é, quando a única maneira de obter o vetor nulo é igualando todos os coeficientes a zero, a representação de qualquer vetor do gerador é necessariamente única. Essa propriedade define o que significa uma coleção de vetores ser linearmente independente, conceito que será examinado em detalhe no verbete dedicado.

## Espaços vetoriais gerais

A definição de combinação linear dada acima é enunciada para vetores em \( \mathbb{R}^n \), mas o conceito se estende sem modificação a qualquer espaço vetorial sobre um corpo. Seja \( V \) um espaço vetorial sobre um corpo \( \mathbb{F} \), e sejam \( v_1, v_2, \dots, v_k \in V \). Uma combinação linear desses vetores é qualquer elemento de \( V \) da forma:

\[
c_1 v_1 + c_2 v_2 + \dots + c_k v_k
\]

em que \( c_1, c_2, \dots, c_k \in \mathbb{F} \). O corpo \( \mathbb{F} \) pode ser tomado como \( \mathbb{R} \) ou \( \mathbb{C} \), e o espaço vetorial \( V \) pode ser um espaço de polinômios, de matrizes ou de funções contínuas, entre muitos outros. Em cada um desses contextos, as noções de gerador e de independência linear se transferem diretamente, e os resultados estruturais da álgebra linear permanecem válidos em toda a sua generalidade.

## Combinações afins, cônicas e convexas

A noção de combinação linear é a mais geral dentro de uma família de operações relacionadas, todas obtidas impondo restrições aos coeficientes. Cada restrição seleciona um objeto geométrico diferente e um tipo diferente de subconjunto fechado sob a operação correspondente. Se os coeficientes devem somar um:

\[
c_1 + c_2 + \\dots + c_k = 1
\]

a expressão resultante é chamada de combinação afim. O conjunto de todas as combinações afins de uma dada coleção de vetores é um subespaço afim, isto é, uma translação de um subespaço linear que não precisa passar pela origem. Retas e planos que não contêm a origem são exemplos típicos. Se os coeficientes devem ser não negativos:

\[
c_1, c_2, \\dots, c_k \\geq 0
\]

a expressão é chamada de combinação cônica, e o conjunto de todas essas combinações forma um cone convexo. Quadrantes e octantes em \(\\mathbb{R}^n\) são exemplos simples.

Se ambas as condições são impostas simultaneamente, isto é, coeficientes não negativos que somam um, a expressão é chamada de combinação convexa. O conjunto de todas as combinações convexas de uma coleção finita de vetores é um politopo convexo, sendo o exemplo mais simples o segmento que une dois pontos ou o triângulo determinado por três.

> Os subespaços vetoriais são a menor dessas estruturas: toda combinação linear é, em particular, afim, cônica e convexa, de modo que um subespaço é automaticamente todas as três. A recíproca não vale, e é isso que torna essas noções mais gerais.
