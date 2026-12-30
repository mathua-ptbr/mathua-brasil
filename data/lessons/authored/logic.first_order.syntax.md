# Sintaxe da lógica de primeira ordem

As provas matemáticas informais misturam nomes de objetos, operações, relações e quantificadores em prosa, o que obscurece a fronteira entre asserções gramaticais e cadeias mal formadas. A sintaxe de primeira ordem substitui a prosa por uma linguagem formal $\mathcal{L}$ definida indutivamente, cujos termos nomeiam elementos do domínio e cujas fórmulas expressam afirmações sobre eles. Fixar essa gramática com leitura única permite que a recursão sobre a complexidade das fórmulas defina semântica, substituição e dedução formal sem ambiguidade.

## Assinaturas, termos e fórmulas atômicas

Uma assinatura de primeira ordem $\sigma = (\mathcal{C}, \mathcal{F}, \mathcal{R}, \operatorname{ar})$ especifica conjuntos de símbolos de constante $\mathcal{C}$, símbolos de função $\mathcal{F}$ e símbolos de relação $\mathcal{R}$, juntamente com uma aplicação de aridade $\operatorname{ar} \colon \mathcal{F} \cup \mathcal{R} \to \mathbb{Z}_{\ge 1}$. Os símbolos lógicos consistem em um conjunto infinito enumerável de variáveis $\mathrm{Var} = \{v_0, v_1, \dots\}$, igualdade $=$, conectivos booleanos $\neg, \land, \lor, \to, \leftrightarrow$, quantificadores $\forall, \exists$ e parênteses. Os termos são construídos indutivamente a partir de variáveis e constantes, aplicando símbolos de função $n$-ários a $n$-uplas de termos; as fórmulas atômicas têm a forma $t_1 = t_2$ ou $R(t_1, \dots, t_n)$ para um símbolo de relação $n$-ário $R \in \mathcal{R}$.

## Fórmulas indutivas, árvores sintáticas e leitura única

As fórmulas de $\mathcal{L}(\sigma)$ são geradas a partir das fórmulas atômicas por fechamento sob negação, conectivos binários e quantificação $\forall x\,\varphi$ ou $\exists x\,\varphi$. Como os parênteses delimitam cada composto binário, todo termo ou fórmula bem formada tem uma árvore sintática única, cujas folhas são variáveis, constantes ou fórmulas atômicas e cujos nós internos carregam conectivos ou quantificadores. Para uma fórmula binária construída a partir de $m$ conectivos binários e sem operadores unários, a árvore sintática é uma árvore binária cheia com $m + 1$ folhas atômicas e $2m + 1$ nós no total.

## Variáveis livres, ocorrências ligadas e substituição que evita captura

Uma ocorrência de uma variável $x$ dentro de uma fórmula $\varphi$ é **ligada** se estiver dentro do escopo de um quantificador $\forall x$ ou $\exists x$, e **livre** caso contrário. O conjunto $\mathrm{FV}(\varphi)$ das variáveis livres é definido recursivamente: $\mathrm{FV}(\forall x\,\psi) = \mathrm{FV}(\psi) \setminus \{x\}$. Uma fórmula com $\mathrm{FV}(\varphi) = \emptyset$ é uma **sentença**. Um termo $t$ é **livre para $x$ em $\varphi$** quando nenhuma ocorrência livre de $x$ em $\varphi$ está dentro do escopo de um quantificador $\forall y$ ou $\exists y$ para qualquer variável $y \in \mathrm{Var}(t)$; essa condição evita a captura de variáveis durante a substituição $\varphi[t/x]$.

## Definição

Dada uma assinatura $\sigma = (\mathcal{C}, \mathcal{F}, \mathcal{R}, \operatorname{ar})$, o conjunto $\mathrm{Term}(\sigma)$ é o menor conjunto de cadeias finitas que contém $\mathrm{Var} \cup \mathcal{C}$ tal que, se $f \in \mathcal{F}$ tem aridade $n \ge 1$ e $t_1, \dots, t_n \in \mathrm{Term}(\sigma)$, então $f(t_1, \dots, t_n) \in \mathrm{Term}(\sigma)$. O conjunto $\mathrm{Form}(\sigma)$ é o menor conjunto que contém todas as fórmulas atômicas $t_1 = t_2$ e $R(t_1, \dots, t_n)$ (para $R \in \mathcal{R}$ de aridade $n$) e que é fechado sob $\neg\varphi$, $(\varphi \land \psi)$, $(\varphi \lor \psi)$, $(\varphi \to \psi)$, $\forall x\,\varphi$ e $\exists x\,\varphi$ para $x \in \mathrm{Var}$.

## Teorema

**Leitura única para fórmulas de primeira ordem.** Toda $\varphi \in \mathrm{Form}(\sigma)$ é atômica, ou tem um operador principal único: ou $\varphi = \neg\psi$ para um único $\psi$, ou $\varphi = Qx\,\psi$ para um único quantificador $Q \in \{\forall, \exists\}$, variável $x$ e fórmula $\psi$, ou $\varphi = (\psi_1 \circ \psi_2)$ para um único conectivo binário $\circ$ e únicas fórmulas $\psi_1, \psi_2$.

## Demonstração

Dizemos que uma cadeia não vazia é balanceada se contém números iguais de `(` e `)` e todo prefixo próprio tem estritamente mais `(` do que `)` sempre que a cadeia começa com `(`. Por indução estrutural sobre $\mathrm{Form}(\sigma)$, toda fórmula que começa com `(` tem essa propriedade de excesso estrito em todo prefixo próprio, enquanto fórmulas que começam com $\neg$, $\forall$, $\exists$ ou um símbolo atômico não podem começar com `(`. Suponha $(\psi_1 \circ \psi_2) = (\chi_1 \bullet \chi_2)$. Remover o `(` inicial deixa $\psi_1 \circ \psi_2) = \chi_1 \bullet \chi_2)$. Se $\psi_1$ fosse um prefixo próprio de $\chi_1$, então $\psi_1$ teria parênteses esquerdo e direito em número igual, contradizendo a propriedade de excesso estrito de $\chi_1$ se $\chi_1$ começa com `(`, ou contradizendo o comprimento único de prefixo para prefixos atômicos/unários pela hipótese de indução. Por simetria, $\psi_1 = \chi_1$, de onde o próximo símbolo dá $\circ = \bullet$ e o sufixo restante dá $\psi_2 = \chi_2$.

## Exemplo resolvido

Considere a assinatura dos anéis ordenados $\sigma = \{0, 1, +, \cdot, <\}$ e a fórmula
$$\varphi(x, y) \equiv \bigl((x < y) \to \exists z\,(x + z = y \land 0 < z)\bigr).$$
Sua árvore sintática tem raiz $\to$, filho esquerdo atômico $x < y$ e filho direito $\exists z$ aplicado a uma conjunção de dois átomos $x + z = y$ e $0 < z$. Há 2 conectivos binários ($\to$ e $\land$), 1 nó de quantificador unário ($\exists z$) e 3 folhas atômicas, dando $2 + 1 + 3 = 6$ nós de fórmula. A variável $z$ é ligada por $\exists z$, enquanto $x$ e $y$ ocorrem fora de qualquer escopo de quantificador, logo $\mathrm{FV}(\varphi) = \{x, y\}$ e $|\mathrm{FV}(\varphi)| = 2$. Substituir $t = z + 1$ por $x$ capturaria $z$ dentro de $\exists z$, então $z + 1$ não é livre para $x$ em $\varphi$; renomear primeiro a variável ligada $z$ para $w$ produz uma substituição sem captura.

## Contraexemplo

Se os parênteses externos forem omitidos das fórmulas binárias, a leitura única falha imediatamente. A cadeia $P(x) \to Q(x) \to R(x)$ pode ser analisada como $(P(x) \to Q(x)) \to R(x)$ ou como $P(x) \to (Q(x) \to R(x))$, que não são logicamente equivalentes: quando $P(x)$ e $R(x)$ são falsas e $Q(x)$ é verdadeira, a primeira análise resulta em falso, enquanto a segunda resulta em verdadeiro. Do mesmo modo, substituir $y$ por $x$ em $\exists y\,(x \neq y)$ sem verificar a liberdade produz $\exists y\,(y \neq y)$, transformando uma fórmula satisfatível em qualquer domínio de tamanho pelo menos 2 em uma contradição insatisfatível.

### Erro comum

Um erro frequente é tratar um símbolo de variável como globalmente livre ou globalmente ligado em uma fórmula. Em $P(x) \land \exists x\,Q(x)$, a primeira ocorrência de $x$ é livre enquanto a segunda é ligada, logo $x \in \mathrm{FV}(P(x) \land \exists x\,Q(x))$ e apenas a ocorrência livre é substituída ao formar $\varphi[t/x]$.

## Conceitos relacionados

Esta aula se apoia em Quantificadores aninhados e suas negações. Ela fornece a base para Estruturas e interpretações.
