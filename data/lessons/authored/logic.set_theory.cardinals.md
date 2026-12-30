# Aritmética cardinal dos conjuntos

Os números cardinais medem o tamanho de um conjunto pela existência de bijeções, não por uma ordenação. Dois conjuntos têm a mesma cardinalidade, escrito $|A| = |B|$, quando existe uma bijeção $A \to B$. Para conjuntos finitos isso coincide com a contagem, enquanto para conjuntos infinitos a aritmética cardinal tem leis genuinamente diferentes: um conjunto infinito enumerável pode ser bijetado sobre um subconjunto próprio de si mesmo, de modo que $\aleph_0 + \aleph_0 = \aleph_0$ e $\aleph_0 \cdot \aleph_0 = \aleph_0$. Os cardinais são representados em ZFC por ordinais iniciais, isto é, ordinais que não são bijetivos a nenhum ordinal menor, e todo conjunto é equipotente a um único cardinal pelo Princípio da Boa Ordenação.

## Equipotência, adição cardinal e produto cardinal

A **cardinalidade** $|A|$ de um conjunto $A$ é o menor ordinal $\kappa$ para o qual existe uma bijeção $A \to \kappa$; tal ordinal existe pelo Princípio da Boa Ordenação. Um cardinal é um ordinal $\kappa$ sem bijeção sobre nenhum $\lambda < \kappa$. A **soma cardinal** de $\kappa$ e $\lambda$ é $|\kappa \times \{0\} \cup \lambda \times \{1\}|$, e o **produto cardinal** é $|\kappa \times \lambda|$. Para um cardinal finito $n$, o conjunto das partes tem cardinal $2^n$, e o produto cartesiano tem cardinal $|A| \cdot |B|$. A inclusão-exclusão para conjuntos finitos afirma que $|A \cup B| = |A| + |B| - |A \cap B|$, e para conjuntos disjuntos a adição cardinal é a adição comum.

Para cardinais infinitos, a adição e a multiplicação cardinais colapsam: se $\kappa$ e $\lambda$ são cardinais infinitos com $\kappa \le \lambda$, então $\kappa + \lambda = \kappa \cdot \lambda = \lambda$. Em particular $\aleph_0 + \aleph_0 = \aleph_0$ e $\aleph_0 \cdot \aleph_0 = \aleph_0$; a bijeção $\mathbb{N} \times \mathbb{N} \to \mathbb{N}$ dada pela enumeração diagonal $\langle i, j\rangle \mapsto \frac{1}{2}(i+j)(i+j+1) + j$ estabelece a última. A exponenciação cardinal é definida por
$$\kappa^\lambda = |\{f : f \colon \lambda \to \kappa\}|.$$
Para cardinais finitos isso é a exponenciação usual $b^a$ contando funções, e para todos os cardinais $\kappa^\lambda \cdot \kappa^\mu = \kappa^{\lambda+\mu}$ e $(\kappa^\lambda)^\mu = \kappa^{\lambda \cdot \mu}$.

## O teorema de Cantor e o contínuo

O **teorema de Cantor** afirma que, para todo cardinal $\kappa$, o conjunto das partes tem cardinalidade estritamente maior: $\kappa < 2^\kappa$. Para conjuntos finitos isso é o familiar $n < 2^n$ para $n \ge 0$, exceto $0 < 1$. Para conjuntos infinitos a prova é o argumento diagonal: se $f \colon A \to \mathcal{P}(A)$ fosse sobrejetora, defina $D = \{a \in A : a \notin f(a)\}$. Como $D \subseteq A$, a sobrejetividade dá $D = f(a_0)$ para algum $a_0$, e então $a_0 \in D \leftrightarrow a_0 \notin f(a_0) = D$, uma contradição. Logo nenhum conjunto é equipotente ao seu conjunto das partes.

O **contínuo** é o cardinal $\mathfrak{c} = 2^{\aleph_0} = |\mathbb{R}| = |\mathcal{P}(\mathbb{N})|$, estritamente maior que $\aleph_0$ pelo teorema de Cantor. A **Hipótese do Contínuo** HC afirma que $\mathfrak{c} = \aleph_1$, isto é, não existe cardinal estritamente entre $\aleph_0$ e $\mathfrak{c}$. Sua independência de ZFC é discutida nas aulas sobre construtibilidade e forcing. Para análogos finitos do contínuo, um conjunto com $n$ elementos tem $2^n$ subconjuntos, e o número de funções de um conjunto de $n$ elementos para um conjunto de $b$ elementos é $b^n$.

## Aritmética cardinal finita e leis de contagem

Para conjuntos finitos a aritmética cardinal é a contagem comum, e as leis gerais se restringem a identidades combinatórias familiares. Um conjunto com $n$ elementos tem exatamente $2^n$ subconjuntos, e o número de subconjuntos de tamanho $k$ é o coeficiente binomial $\binom{n}{k} = \frac{n!}{k!(n-k)!}$, que conta os subconjuntos de $k$ elementos, enquanto o número de $k$-uplas ordenadas de elementos distintos é o fatorial decrescente $n(n-1)\cdots(n-k+1) = \frac{n!}{(n-k)!}$. O número de funções de um conjunto de $n$ elementos para um conjunto de $b$ elementos é $b^n$, o número de injeções de um conjunto de $k$ elementos em um conjunto de $n$ elementos é o fatorial decrescente, e o número de subconjuntos de tamanho no máximo $k$ é $\sum_{i=0}^k \binom{n}{i}$. A inclusão-exclusão generaliza $|A \cup B| = |A| + |B| - |A \cap B|$ para três conjuntos: $|A \cup B \cup C| = |A|+|B|+|C| - |A \cap B| - |A \cap C| - |B \cap C| + |A \cap B \cap C|$. Essas fórmulas finitas são a base para as questões de contagem de modelos em computabilidade e lógica, e permanecem válidas em ZFC para cardinais finitos sem qualquer Escolha.

## Definição

Os conjuntos $A$ e $B$ são **equipotentes** (têm a mesma cardinalidade) se existe uma bijeção $f \colon A \to B$. O **cardinal** $|A|$ é o menor ordinal $\kappa$ tal que $A$ é equipotente a $\kappa$. Para cardinais $\kappa$ e $\lambda$, as operações cardinais são
$$\kappa + \lambda = |(\kappa \times \{0\}) \cup (\lambda \times \{1\})|, \qquad \kappa \cdot \lambda = |\kappa \times \lambda|, \qquad \kappa^\lambda = |\kappa^\lambda|,$$
onde $\kappa^\lambda$ à direita denota o conjunto das funções de $\lambda$ em $\kappa$. Um cardinal infinito $\kappa$ é **enumerável** se $\kappa \le \aleph_0$ e **não enumerável** se $\kappa > \aleph_0$.

## Teorema

**Leis da aritmética cardinal e teorema de Cantor.** (1) Para todos os cardinais $\kappa$ e $\lambda$, $\kappa + \lambda = \lambda + \kappa$ e $\kappa \cdot \lambda = \lambda \cdot \kappa$. (2) Se $\kappa$ e $\lambda$ são cardinais infinitos com $\kappa \le \lambda$, então $\kappa + \lambda = \kappa \cdot \lambda = \lambda$. (3) Para todo conjunto $A$, $|A| < |\mathcal{P}(A)|$, logo $2^{|A|} > |A|$; em particular $\aleph_0 < 2^{\aleph_0}$. (4) Para quaisquer conjuntos $A$ e $B$, $|A \cup B| = |A| + |B| - |A \cap B|$ quando os três conjuntos são finitos.

## Prova

(1) As aplicações $(a, 0) \mapsto (a, 1)$ e $(b, 1) \mapsto (b, 0)$ dão uma bijeção $(\kappa \times \{0\}) \cup (\lambda \times \{1\}) \to (\lambda \times \{0\}) \cup (\kappa \times \{1\})$, provando a comutatividade da adição cardinal. A aplicação de troca de coordenadas $(x, y) \mapsto (y, x)$ é uma bijeção $\kappa \times \lambda \to \lambda \times \kappa$, provando a comutatividade da multiplicação.

(2) Suponha $\kappa$ e $\lambda$ infinitos com $\kappa \le \lambda$. Primeiro prove $\lambda \cdot \lambda = \lambda$. Bem-ordene $\lambda \times \lambda$ pela **ordem lexicográfica reversa**: defina $(x, y) \prec (x', y')$ quando $\max(x, y) < \max(x', y')$, ou os máximos são iguais e $x < x'$, ou $x = x'$ e $y < y'$. Esta é uma boa ordenação porque cada fibra sobre um máximo $\alpha$ é o produto finito $\alpha \times \alpha$ de ordinais abaixo de $\alpha$ ordenados lexicograficamente, e a função máximo decresce estritamente ao longo de qualquer cadeia descendente. Para cada $\alpha < \lambda$, o segmento inicial com máximo no máximo $\alpha$ tem tipo de ordem $\alpha \cdot \alpha + \cdots$ e cardinalidade no máximo $|\alpha| \cdot \aleph_0 < \lambda$: por indução transfinita sobre o cardinal infinito $\lambda$, todo cardinal menor $\alpha$ satisfaz $\alpha \cdot \alpha = \alpha$, de modo que o segmento inicial tem cardinal no máximo $\alpha$ e é limitado por $\lambda$. Logo o tipo de ordem de $\lambda \times \lambda$ é no máximo $\lambda$, enquanto a diagonal $\{(\alpha, \alpha) : \alpha < \lambda\}$ mostra que é no mínimo $\lambda$. Portanto $|\lambda \times \lambda| = \lambda$. Agora a adição cardinal é o tamanho de uma união disjunta de cópias, então $\lambda \le \kappa + \lambda \le \lambda + \lambda = |\lambda \times \{0, 1\}| \le |\lambda \times \lambda| = \lambda$, dando $\kappa + \lambda = \lambda$. Analogamente $\lambda \le \kappa \cdot \lambda \le \lambda \cdot \lambda = \lambda$, logo $\kappa \cdot \lambda = \lambda$.

(3) A aplicação $a \mapsto \{a\}$ injeta $A$ em $\mathcal{P}(A)$, logo $|A| \le |\mathcal{P}(A)|$. Se $f \colon A \to \mathcal{P}(A)$ fosse sobrejetora, o conjunto $D = \{a \in A : a \notin f(a)\}$ seria um subconjunto de $A$ com $D = f(a_0)$ para algum $a_0 \in A$. Então $a_0 \in D$ se e somente se $a_0 \notin f(a_0) = D$, uma contradição. Logo nenhuma sobrejeção existe, então $|A| < |\mathcal{P}(A)|$, e $\mathcal{P}(A)$ é equipotente ao conjunto $2^A$ das funções características, dando $|\mathcal{P}(A)| = 2^{|A|}$.

(4) Para conjuntos finitos, $A \cup B$ é a união disjunta de $A \setminus B$, $B \setminus A$ e $A \cap B$, logo $|A \cup B| = |A \setminus B| + |B \setminus A| + |A \cap B| = (|A| - |A \cap B|) + (|B| - |A \cap B|) + |A \cap B| = |A| + |B| - |A \cap B|$.

## Exemplo resolvido

Calcule várias quantidades cardinais finitas e infinitas. Se $|A| = 14$, $|B| = 11$ e $|A \cap B| = 5$, então $|A \cup B| = 14 + 11 - 5 = 20$, o produto $|A \times B| = 14 \cdot 11 = 154$, e o conjunto das funções de um conjunto de 3 elementos para um conjunto de 5 elementos tem cardinal $5^3 = 125$. Se um conjunto tem $n = 6$ elementos, seu conjunto das partes tem $2^6 = 64$ elementos. Para uma verificação infinita, $\aleph_0 + \aleph_0 = \aleph_0$ porque os números pares formam uma cópia de $\aleph_0$ e os ímpares outra, e $\mathbb{N} \times \mathbb{N}$ é enumerável pela enumeração diagonal: para $(i, j)$ com $i + j = 2$ os pares são $(0,2), (1,1), (2,0)$ enumerados nos índices $4, 5, 6$ pela fórmula $\frac{1}{2}(i+j)(i+j+1) + j$, e somando sobre diagonais finitas obtém-se uma bijeção. O número de subconjuntos de um conjunto de 8 elementos de tamanho no máximo 2 é $\binom{8}{0} + \binom{8}{1} + \binom{8}{2} = 1 + 8 + 28 = 37$.

## Contraexemplo

A identidade $|A \cup B| = |A| + |B|$ falha sem disjunção: para $A = B = \{1, 2, 3\}$ o lado esquerdo é 3 enquanto o lado direito é 6. Do mesmo modo, para cardinais infinitos, a subtração ingênua não faz sentido: $\aleph_0 - \aleph_0$ não está definido porque subtrair um subconjunto infinito enumerável de um conjunto infinito enumerável pode deixar 0 elementos (remova todo o $\mathbb{N}$), um número finito não vazio de elementos (remova todos menos um) ou um conjunto infinito enumerável (remova os números pares). A aritmética cardinal não tem operação de subtração. Outra inferência falha é que todo cardinal infinito deve ser $\aleph_0$ ou $2^{\aleph_0}$; essa afirmação é a Hipótese do Contínuo e é independente, e não um teorema de ZFC.

### Erro comum

Um erro frequente é concluir do teorema de Cantor que não existem cardinais infinitos entre $\aleph_0$ e $2^{\aleph_0}$ porque o intervalo dos números reais é denso. A cardinalidade trata de bijeções, não de densidade de ordem; o intervalo real $(0,1)$ tem cardinalidade $2^{\aleph_0}$ e pode ser particionado em uma quantidade enumerável de conjuntos como $[1/(n+1), 1/n)$, cada um de cardinalidade $2^{\aleph_0}$, o que não produz um cardinal entre $\aleph_0$ e $2^{\aleph_0}$. Se tal cardinal existe é precisamente a Hipótese do Contínuo, que é independente de ZFC.

## Conceitos relacionados

Esta aula se baseia em Ordinais e boa ordenação e Cardinalidade de conjuntos. Ela fornece a base para Cofinalidade e cardinais regulares, a Hipótese do Contínuo e o Axioma da Escolha.
