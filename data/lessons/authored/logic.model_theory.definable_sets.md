# Conjuntos definíveis

Toda fórmula de primeira ordem $\varphi(x_1, \dots, x_n)$ recorta um subconjunto de $M^n$ dentro de uma estrutura $\mathcal{M}$: as tuplas que tornam $\varphi$ verdadeira. Estudar a coleção $\mathrm{Def}(\mathcal{M})$ dos conjuntos definíveis traduz a lógica em geometria e álgebra — os conectivos booleanos tornam-se operações de conjuntos, os quantificadores tornam-se projeções de coordenadas e os automorfismos revelam limites rígidos sobre o que pode ser definido sem parâmetros. Determinar se um subconjunto é definível (ou provar que não é) é uma técnica central em teoria dos modelos, álgebra e ciência da computação.

## Subconjuntos definíveis sem parâmetros versus parametricamente definíveis

Seja $\mathcal{M}$ uma $\mathcal{L}$-estrutura e $A \subseteq M$ um conjunto de parâmetros. Um subconjunto $X \subseteq M^n$ é **$A$-definível** se existirem uma $\mathcal{L}$-fórmula $\varphi(x_1, \dots, x_n, y_1, \dots, y_m)$ e uma tupla de parâmetros $\bar{b} \in A^m$ tais que
$$X = \varphi(\mathcal{M}, \bar{b}) = \bigl\{\bar{a} \in M^n : \mathcal{M} \models \varphi(\bar{a}, \bar{b})\bigr\}.$$
Quando $A = \emptyset$, $X$ é **$\emptyset$-definível** (definível sem parâmetros); quando $A = M$, $X$ é simplesmente **definível** (com parâmetros). Para todo $n \ge 1$, a família $\mathrm{Def}_n(\mathcal{M}, A)$ dos subconjuntos $A$-definíveis de $M^n$ forma uma álgebra de Boole fechada sob uniões, interseções e complementos finitos, e a família graduada $\{\mathrm{Def}_n(\mathcal{M}, A)\}_{n \ge 1}$ é fechada sob produtos cartesianos e projeções de coordenadas $\pi \colon M^{n+1} \to M^n$ (correspondentes a $\exists x_{n+1}$).

## Teste de invariância por automorfismo para não definibilidade

Como todo automorfismo $\sigma \in \mathrm{Aut}(\mathcal{M})$ preserva a verdade de todas as $\mathcal{L}$-fórmulas, qualquer conjunto $A$-definível $X \subseteq M^n$ deve ser invariante como conjunto sob todo automorfismo $\sigma \in \mathrm{Aut}(\mathcal{M}/A)$ que fixa $A$ ponto a ponto: $\bar{a} \in X \iff \sigma(\bar{a}) \in X$. Equivalentemente, todo subconjunto $A$-definível é uma união de órbitas de $\mathrm{Aut}(\mathcal{M}/A)$ em $M^n$. Isso fornece um método puramente algébrico e preciso para provar não definibilidade: para mostrar que $X$ não é $A$-definível, exiba um único automorfismo $\sigma \in \mathrm{Aut}(\mathcal{M}/A)$ que leve algum $\bar{a} \in X$ para fora de $X$.

## Conjuntos definíveis em modelos finitos e álgebras de órbitas

Em uma estrutura finita $\mathcal{M}$ de tamanho $d$ em uma assinatura finita, todo singleton $\{a\}$ é $M$-definível via $x = a$, de modo que *todo* subconjunto de $M^n$ é $M$-definível ($2^{d^n}$ conjuntos). Sem parâmetros ($A = \emptyset$), porém, a situação é muito mais restrita: pela teoria de modelos finitos, um subconjunto $X \subseteq M^n$ é $\emptyset$-definível **se e somente se** $X$ é uma união de $\mathrm{Aut}(\mathcal{M})$-órbitas em $M^n$. Assim, se $\mathrm{Aut}(\mathcal{M})$ particiona $M^n$ em $r$ órbitas, existem exatamente $2^r$ subconjuntos $\emptyset$-definíveis de $M^n$.

## Definição

Seja $\mathcal{M}$ uma $\mathcal{L}$-estrutura e $A \subseteq M$.
1. $X \subseteq M^n$ é **$A$-definível** em $\mathcal{M}$ se, e somente se, $X = \{\bar{a} \in M^n : \mathcal{M} \models \varphi(\bar{a}, \bar{b})\}$ para alguma $\mathcal{L}$-fórmula $\varphi(\bar{x}, \bar{y})$ e algum $\bar{b} \in A^m$.
2. $\mathrm{Aut}(\mathcal{M}/A) = \{\sigma \in \mathrm{Aut}(\mathcal{M}) : \forall a \in A,\ \sigma(a) = a\}$ é o estabilizador ponto a ponto de $A$.
3. Um elemento $a \in M$ é **definível sobre $A$** ($a \in \mathrm{dcl}(A)$) se, e somente se, o singleton $\{a\}$ é $A$-definível; $a$ é **algébrico sobre $A$** ($a \in \mathrm{acl}(A)$) se, e somente se, $a$ pertence a algum subconjunto $A$-definível finito.

## Teorema

**Teorema da Invariância por Automorfismo (e Recíproca Finita).**
1. Se $X \subseteq M^n$ é $A$-definível em $\mathcal{M}$ e $\sigma \in \mathrm{Aut}(\mathcal{M}/A)$, então $\sigma(X) = X$.
2. Se $\mathcal{M}$ é finita (em uma assinatura finita), então $X \subseteq M^n$ é $\emptyset$-definível se, e somente se, $\sigma(X) = X$ para todo $\sigma \in \mathrm{Aut}(\mathcal{M})$.

## Demonstração

Para (1), escreva $X = \varphi(\mathcal{M}, \bar{b})$ com $\bar{b} \in A^m$. Como $\sigma$ é um automorfismo de $\mathcal{M}$ que fixa $A$ ponto a ponto, $\sigma(\bar{b}) = \bar{b}$. Pela invariância da satisfação de Tarski sob isomorfismos, para todo $\bar{a} \in M^n$,
$$\bar{a} \in X \iff \mathcal{M} \models \varphi(\bar{a}, \bar{b}) \iff \mathcal{M} \models \varphi(\sigma(\bar{a}), \sigma(\bar{b})) \iff \sigma(\bar{a}) \in X,$$
o que prova $\sigma(X) = X$. Para (2), seja $M = \{m_1, \dots, m_d\}$ e seja $\Delta(z_1, \dots, z_d)$ a conjunção de todas as fórmulas atômicas e atômicas negadas satisfeitas por $(m_1, \dots, m_d)$ em $\mathcal{M}$, juntamente com $\bigwedge_{i < j} (z_i \neq z_j)$. Para qualquer tupla $\bar{a} = (m_{i_1}, \dots, m_{i_n}) \in M^n$, a fórmula
$$\theta_{\bar{a}}(x_1, \dots, x_n) \equiv \exists z_1 \dots \exists z_d\,\Bigl(\Delta(z_1, \dots, z_d) \land \bigwedge_{r=1}^n (x_r = z_{i_r})\Bigr)$$
é satisfeita por $\bar{c} \in M^n$ se, e somente se, existe uma bijeção $m_j \mapsto z_j$ que preserva toda a estrutura (isto é, um automorfismo $\sigma \in \mathrm{Aut}(\mathcal{M})$) levando $\bar{a}$ em $\bar{c}$. Portanto, $\theta_{\bar{a}}$ define exatamente a $\mathrm{Aut}(\mathcal{M})$-órbita de $\bar{a}$, e tomar a disjunção finita sobre todas as órbitas contidas em um conjunto $\mathrm{Aut}(\mathcal{M})$-invariante $X$ define $X$ sem parâmetros.

## Exemplo resolvido

Considere o ciclo dirigido finito $\mathcal{M} = (\mathbb{Z}/6\mathbb{Z}, E)$ em que $(u, v) \in E$ se, e somente se, $v \equiv u + 1 \pmod 6$. Seu grupo de automorfismos é o grupo cíclico de rotações $\mathbb{Z}/6\mathbb{Z}$ de ordem 6. Em $M^1$, as rotações agem transitivamente (1 órbita), de modo que existem apenas $2^1 = 2$ subconjuntos $\emptyset$-definíveis de $M$ ($\emptyset$ e $M$). Em $M^2$, todo par $(u, v)$ é classificado de modo único a menos de rotação pelo deslocamento cíclico $(v - u) \bmod 6 \in \{0, 1, 2, 3, 4, 5\}$, o que dá $r = 6$ órbitas e, portanto, $2^6 = 64$ relações binárias $\emptyset$-definíveis em $\mathcal{M}$ (muito menos que as $2^{36}$ relações binárias parametricamente definíveis).

## Contraexemplo

Em uma estrutura **infinita**, a invariância sob $\mathrm{Aut}(\mathcal{M})$ *não* é suficiente para a $\emptyset$-definibilidade. Tome o modelo padrão da aritmética $\mathcal{M} = (\mathbb{N}, 0, S, +, \cdot)$. Todo elemento $n \in \mathbb{N}$ é nomeado por um termo fechado $S^n(0)$, de modo que $\mathrm{Aut}(\mathcal{M}) = \{\mathrm{id}\}$ é trivial e *todo* subconjunto $X \subseteq \mathbb{N}$ ($2^{\aleph_0}$ deles) é $\mathrm{Aut}(\mathcal{M})$-invariante. No entanto, a linguagem é enumerável, de modo que existem apenas $\aleph_0$ fórmulas de primeira ordem e, portanto, apenas $\aleph_0$ subconjuntos definíveis de $\mathbb{N}$ — incontáveis subconjuntos $\mathrm{Aut}(\mathcal{M})$-invariantes são não definíveis.

### Erro comum

Os estudantes frequentemente provam que um subconjunto não é $\emptyset$-definível mostrando que um automorfismo não trivial o move, e então concluem erroneamente que ele também não é definível *com parâmetros*. Em $(\mathbb{C}, +, \cdot)$, a conjugação complexa troca $i$ e $-i$, provando que $\{i\}$ não é $\emptyset$-definível (embora $i \in \mathrm{acl}(\emptyset)$ via $x^2 + 1 = 0$), ao passo que $\{i\}$ é trivialmente definível sobre o parâmetro $A = \{i\}$ por $x = i$.

## Conceitos relacionados

Esta aula baseia-se em Satisfação e verdade de Tarski e em Eliminação de quantificadores.
