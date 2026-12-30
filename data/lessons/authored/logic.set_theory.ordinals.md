# Ordinais e boa ordenação

Os ordinais generalizam os números naturais para medir o tipo de ordem de qualquer boa ordenação. Em ZFC, um ordinal de von Neumann é um conjunto transitivo bem ordenado por $\in$, o que faz com que cada ordinal seja literalmente o conjunto de todos os ordinais menores que ele. Essa codificação fornece um representante canônico para cada tipo de ordem, sustenta a indução e a recursão transfinitas e fornece a indexação para a hierarquia cumulativa e a aritmética cardinal. Os dois fatos principais são que toda boa ordenação é isomorfa a um único ordinal e que a classe dos ordinais é ela mesma bem ordenada por $\in$.

## Ordinais de von Neumann e conjuntos transitivos

Um conjunto $A$ é **transitivo** quando todo elemento de um elemento de $A$ é um elemento de $A$: $\forall x \in A\,\forall y \in x\,(y \in A)$. Um **ordinal de von Neumann** é um conjunto transitivo $A$ tal que $\in$ restrito a $A$ é uma boa ordenação estrita de $A$. O conjunto vazio $\emptyset$ é um ordinal, geralmente escrito 0; o sucessor de um ordinal $\alpha$ é $\alpha + 1 = \alpha \cup \{\alpha\}$, e um ordinal não nulo que não é sucessor é um **ordinal limite**, como $\omega = \{0, 1, 2, \dots\}$.

Todo ordinal $\alpha$ é igual ao conjunto dos ordinais estritamente menores que ele: $\alpha = \{\beta : \beta < \alpha\}$. Consequentemente:
- $0 = \emptyset$;
- $1 = \{0\} = \{\emptyset\}$;
- $2 = \{0, 1\}$;
- $\alpha < \beta$ vale se e somente se $\alpha \in \beta$;
- os ordinais são linearmente ordenados por $\in$ e, de fato, bem ordenados: toda classe não vazia de ordinais tem um menor elemento.

Os ordinais finitos coincidem com os números naturais, e a operação de sucessor $n \mapsto n + 1$ dá a aritmética familiar. O ordinal $\omega$ é o primeiro ordinal infinito e contém exatamente os ordinais finitos como elementos. Ordinais como $\omega + 1 = \omega \cup \{\omega\}$, $\omega \cdot 2$ e $\omega^2$ medem os tipos de ordem de boas ordenações infinitas; uma boa ordenação em que todo elemento tem finitos predecessores tem tipo de ordem no máximo $\omega$, enquanto o tipo de ordem de duas cópias de $\omega$ colocadas em sequência é $\omega + \omega = \omega \cdot 2$.

## Aritmética ordinal finita e transfinita

A adição ordinal é definida por recursão transfinita no argumento da direita:
$$\alpha + 0 = \alpha, \qquad \alpha + (\beta + 1) = (\alpha + \beta) + 1, \qquad \alpha + \lambda = \sup_{\beta < \lambda}(\alpha + \beta) \text{ para } \lambda \text{ limite}.$$
Para ordinais finitos $m$ e $n$, a aritmética comum coincide: $m + n$ é a soma usual e $m \cdot n$ é o produto usual. Para ordinais infinitos, a adição não é comutativa: $1 + \omega = \omega$ enquanto $\omega + 1 > \omega$, e $\omega + 1$ tem um maior elemento enquanto $\omega$ não tem. A multiplicação ordinal satisfaz
$$\alpha \cdot 0 = 0, \qquad \alpha \cdot (\beta + 1) = \alpha \cdot \beta + \alpha, \qquad \alpha \cdot \lambda = \sup_{\beta < \lambda}(\alpha \cdot \beta) \text{ para } \lambda \text{ limite}.$$
Assim, $2 \cdot \omega = \sup_{n < \omega} 2n = \omega$ enquanto $\omega \cdot 2 = \omega + \omega$. A exponenciação ordinal define $\alpha^0 = 1$, $\alpha^{\beta+1} = \alpha^\beta \cdot \alpha$ e $\alpha^\lambda = \sup_{\beta < \lambda}\alpha^\beta$ para limites; então $2^\omega = \sup_n 2^n = \omega$ como ordinal, enquanto o cardinal $2^{\aleph_0}$ é uma noção diferente. Todo ordinal tem uma única **forma normal de Cantor** $\alpha = \omega^{\beta_1} c_1 + \cdots + \omega^{\beta_k} c_k$ com $\beta_1 > \cdots > \beta_k$ e coeficientes finitos positivos $c_i$.

## Forma normal de Cantor e ordinais limites

Todo ordinal $\alpha > 0$ tem uma única **forma normal de Cantor** $\alpha = \omega^{\beta_1} c_1 + \cdots + \omega^{\beta_k} c_k$ com ordinais $\beta_1 > \cdots > \beta_k \ge 0$ e coeficientes naturais positivos $c_i$, o que torna a aritmética ordinal computacionalmente transparente: o termo dominante domina a adição, de modo que somar $\omega^\gamma$ com $\gamma < \beta_k$ acrescenta um novo termo inferior à direita, enquanto colocar $\omega^\gamma$ com $\gamma > \beta_1$ à esquerda absorve toda a expressão. Um ordinal não nulo é um **ordinal sucessor** se tem a forma $\alpha + 1$ e um **ordinal limite** se não é 0 nem sucessor; equivalentemente, $\lambda = \bigcup_{\beta < \lambda} \beta$ e $\operatorname{cf}(\lambda) \le \lambda$. O primeiro ordinal limite infinito é $\omega$, seguido por $\omega + \omega = \omega \cdot 2$, $\omega^2$ e $\omega^\omega$; o supremo da torre $\omega, \omega^\omega, \omega^{\omega^\omega}, \dots$ é o ordinal $\varepsilon_0$, o menor ponto fixo de $\alpha \mapsto \omega^\alpha$, que é o ordinal da teoria da prova da aritmética de Peano. Os ordinais limites não são sucessores de nenhum ordinal e são tratados pela cláusula de limite na indução e na recursão transfinita.

## Definição

Um **conjunto transitivo** $A$ satisfaz $\forall x \in A\,(x \subseteq A)$. Um **ordinal de von Neumann** é um conjunto transitivo $A$ tal que a relação $\in$ restrita a $A$ é uma boa ordenação estrita de $A$. O **tipo de ordem** de uma boa ordenação $(W, <)$ é o único ordinal $\alpha$ para o qual existe um isomorfismo de ordem $(W, <) \cong (\alpha, \in)$. Um **ordinal limite** é um ordinal $\alpha \neq 0$ tal que $\beta < \alpha$ implica $\beta + 1 < \alpha$, equivalentemente $\alpha = \bigcup \alpha$ e $\alpha$ não é sucessor. O **sucessor** de $\alpha$ é $\alpha + 1 = \alpha \cup \{\alpha\}$.

## Teorema

**Representação ordinal e boa ordenação.** (1) A classe dos ordinais é linearmente ordenada por $\in$, e toda subclasse não vazia tem um menor elemento. (2) Toda boa ordenação $(W, <)$ é isomorfa a um único ordinal de von Neumann, seu tipo de ordem. (3) O sucessor de todo ordinal é um ordinal, o supremo de um conjunto não vazio de ordinais é um ordinal, e os ordinais finitos podem ser definidos recursivamente por $0 = \emptyset$ e $n + 1 = n \cup \{n\}$.

## Demonstração

Para (1), a transitividade dos ordinais significa que se $\alpha \in \beta$ então todo elemento de $\alpha$ pertence a $\beta$, logo $\alpha \subseteq \beta$; se $\alpha \neq \beta$ então $\alpha$ é um segmento inicial próprio de $\beta$. Para mostrar que dois ordinais quaisquer são comparáveis, sejam $\alpha$ e $\beta$ ordinais e suponha $\alpha \not\subseteq \beta$. Como $\alpha$ é bem ordenado por $\in$, escolha o menor $\delta \in \alpha$ com $\delta \notin \beta$. Para todo $\xi \in \beta$ afirmamos que $\xi \in \delta$: caso contrário, como $\xi$ e $\delta$ são ordinais, ou $\delta \in \xi$ ou $\xi = \delta$; o caso $\xi = \delta$ contradiz $\delta \notin \beta$, e $\delta \in \xi \in \beta$ contradiz $\delta \notin \beta$ pela transitividade de $\beta$. Assim, $\beta \subseteq \delta$, e todo elemento de $\delta$ está em $\alpha$ e, pela minimalidade de $\delta$, em $\beta$; logo $\beta = \delta \in \alpha$. Portanto, ou $\alpha \subseteq \beta$ ou $\beta \in \alpha$, e aplicando o mesmo argumento simetricamente obtemos $\alpha \in \beta$, $\alpha = \beta$ ou $\beta \in \alpha$. Para a boa ordenação, se uma classe não vazia $C$ de ordinais não tivesse menor elemento, então todo $\alpha \in C$ conteria algum $\beta \in C$; o axioma da escolha dependente constrói uma cadeia $\in$-descendente infinita $\alpha_0 \ni \alpha_1 \ni \cdots$, contradizendo o axioma da Fundação (equivalentemente, a indução transfinita sobre um ordinal fixo em $C$ já exclui tal cadeia).

Para (2), seja $(W, <)$ uma boa ordenação. Por recursão transfinita, defina $f(\alpha)$ como o menor elemento de $W$ que não está em $\{f(\beta) : \beta < \alpha\}$ quando tal elemento existe. O axioma da substituição produz o conjunto de valores $f(\beta)$, e como $W$ é um conjunto, a recursão não pode continuar por todos os ordinais sem esgotar $W$; o primeiro ordinal $\theta$ para o qual $W = \{f(\beta) : \beta < \theta\}$ dá um isomorfismo de ordem $\theta \to W$. Unicidade: se dois ordinais $\theta$ e $\theta'$ são ambos isomorfos em ordem a $W$, sua composição é um automorfismo de uma boa ordenação; o menor elemento movido leva a um elemento movido estritamente menor, contradição, logo o isomorfismo é a identidade e $\theta = \theta'$.

Para (3), se $\alpha$ é um ordinal então $\alpha + 1 = \alpha \cup \{\alpha\}$ é transitivo: um elemento $x \in \alpha + 1$ é ou $x \in \alpha$ (logo $x \subseteq \alpha \subseteq \alpha+1$) ou $x = \alpha$ (logo $x \subseteq \alpha \subseteq \alpha+1$), e $\in$ é uma boa ordenação que acrescenta $\alpha$ como maior elemento. Se $S$ é um conjunto não vazio de ordinais, $\bigcup S$ é um ordinal e é o menor ordinal $\ge$ todo elemento de $S$; se $S$ é um conjunto de ordinais, $\bigcup S$ é um conjunto pelo axioma da União. Os ordinais finitos surgem por indução: $0 = \emptyset$ é um ordinal, e se $n$ é um ordinal finito então $n + 1 = n \cup \{n\}$ tem exatamente $n + 1$ elementos e é um ordinal.

## Exemplo resolvido

Verifique a aritmética ordinal finita a partir das definições recursivas. O sucessor de 3 é $3 + 1 = 3 \cup \{3\} = \{0, 1, 2, 3\} = 4$; logo $3 + 1 = 4$. Usando a recursão $\alpha + (\beta+1) = (\alpha+\beta)+1$, para $\alpha = 5$ e $\beta = 4$:
$$5 + 0 = 5,\quad 5 + 1 = 6,\quad 5 + 2 = 7,\quad 5 + 3 = 8,\quad 5 + 4 = 9,$$
logo $5 + 4 = 9$. Para a multiplicação com $\alpha = 4$ e $\beta = 3$: $4 \cdot 0 = 0$, $4 \cdot 1 = 4$, $4 \cdot 2 = 8$, $4 \cdot 3 = 12$. Para um limite, $\omega + 1 = (\omega) + 1 = \omega \cup \{\omega\}$ tem $\omega$ como seu maior elemento, enquanto $1 + \omega = \sup_{n < \omega}(1 + n) = \omega$. O tipo de ordem de $b$ cópias de um bloco finito de tamanho $k$ colocadas em sequência é o ordinal finito $k \cdot b$; para $b = 7$ blocos de $k = 6$ elementos, o tipo de ordem é 42. Na boa ordenação de $n$ elementos, o número de comparações estritas $x < y$ entre elementos distintos é $\binom{n}{2}$; para $n = 10$ isso é 45.

## Contraexemplo

As leis usuais da aritmética para ordinais finitos falham para os infinitos. A comutatividade da adição falha: $1 + \omega = \omega$ mas $\omega + 1 > \omega$. Para a multiplicação, $2 \cdot \omega = \sup_n 2n = \omega$, enquanto $\omega \cdot 2 = \omega + \omega > \omega$. Além disso, um conjunto linearmente ordenado não precisa ser bem ordenado: os racionais $(\mathbb{Q}, <)$ não têm menor elemento e contêm cadeias descendentes infinitas, logo não são isomorfos em ordem a nenhum ordinal. Os inteiros $(\mathbb{Z}, <)$ também não são bem ordenados. Mesmo uma boa ordenação enumerável pode exceder $\omega$: a ordem em $\mathbb{N}$ com todos os números ímpares antes de todos os pares tem tipo de ordem $\omega + \omega$, não $\omega$, porque os números pares formam uma segunda cópia de $\omega$ após a primeira.

### Erro comum

Uma confusão comum é tratar a exponenciação ordinal $2^\omega$ como a cardinalidade do conjunto das partes de $\omega$. Como ordinal, $2^\omega = \sup_{n < \omega} 2^n = \omega$, porque os números finitos $2^n$ são cofinais em $\omega$; como cardinal, $2^{\aleph_0}$ denota a cardinalidade de $\mathcal{P}(\omega)$ e é não enumerável pelo teorema de Cantor. As duas operações compartilham a notação, mas têm definições e valores diferentes. De modo semelhante, $\alpha + \beta$ na aritmética ordinal não é simétrico, e deve-se aplicar a recursão no argumento da direita $\beta$ em vez do argumento da esquerda $\alpha$.

## Conceitos relacionados

Esta lição se baseia nos axiomas de ZFC e em Ordens parciais. Ela fornece a base para Indução e recursão transfinita, Aritmética cardinal de conjuntos e Cofinalidade e cardinais regulares.
