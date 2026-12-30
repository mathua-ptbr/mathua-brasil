# Estruturas e interpretações

Uma linguagem formal de primeira ordem é puramente sintática: símbolos como $+$, $<$ ou $E$ não carregam significado intrínseco até que uma interpretação lhes atribua objetos matemáticos concretos. Uma $\mathcal{L}$-estrutura fornece um universo de discurso não vazio juntamente com elementos, operações e relações escolhidos, compatíveis com as aridades da assinatura. Separar sintaxe de semântica permite que um único conjunto de axiomas descreva simultaneamente grupos, grafos, ordens lineares ou modelos aritméticos, e nos permite comparar estruturas por meio de homomorfismos e subestruturas.

## Domínios não vazios e interpretações de símbolos

Para uma assinatura $\sigma = (\mathcal{C}, \mathcal{F}, \mathcal{R}, \operatorname{ar})$, uma **$\mathcal{L}$-estrutura** $\mathcal{M}$ consiste em um conjunto não vazio $M$ (o universo ou domínio) e uma aplicação de interpretação que associa a cada $c \in \mathcal{C}$ um elemento $c^{\mathcal{M}} \in M$, a cada $f \in \mathcal{F}$ $n$-ária uma função total $f^{\mathcal{M}} \colon M^n \to M$ e a cada $R \in \mathcal{R}$ $n$-ária um subconjunto $R^{\mathcal{M}} \subseteq M^n$. Em um domínio finito de tamanho $|M| = d$, há $d$ escolhas para cada constante, $d^{d^n}$ funções $n$-árias totais e $2^{d^n}$ relações $n$-árias possíveis.

## Homomorfismos, imersões e isomorfismos

Um **homomorfismo** $h \colon \mathcal{M} \to \mathcal{N}$ entre $\mathcal{L}$-estruturas é uma função $h \colon M \to N$ que preserva constantes ($h(c^{\mathcal{M}}) = c^{\mathcal{N}}$), comuta com todo símbolo de função ($h(f^{\mathcal{M}}(\bar{a})) = f^{\mathcal{N}}(h(\bar{a}))$) e preserva relações ($\bar{a} \in R^{\mathcal{M}} \implies h(\bar{a}) \in R^{\mathcal{N}}$). Se $h$ é injetora e reflete relações ($\bar{a} \in R^{\mathcal{M}} \iff h(\bar{a}) \in R^{\mathcal{N}}$), então $h$ é uma **imersão**. Uma imersão sobrejetora é um **isomorfismo**, denotado $\mathcal{M} \cong \mathcal{N}$.

## Subestruturas e submodelos gerados

Um subconjunto não vazio $A \subseteq M$ sustenta uma **subestrutura** $\mathcal{A} \subseteq \mathcal{M}$ se e somente se $A$ contém $c^{\mathcal{M}}$ para todo $c \in \mathcal{C}$ e é fechado sob $f^{\mathcal{M}}$ para todo $f \in \mathcal{F}$; as relações em $A$ são então forçadas a ser as restrições $R^{\mathcal{A}} = R^{\mathcal{M}} \cap A^n$. Para qualquer subconjunto $X \subseteq M$, a interseção de todas as subestruturas que contêm $X$ (supondo $\mathcal{C} \cup X \neq \emptyset$) é a única menor subestrutura $\langle X \rangle_{\mathcal{M}}$ gerada por $X$, cujos elementos são exatamente todas as avaliações de $\mathcal{L}$-termos com parâmetros em $X$.

## Definição

Seja $\sigma = (\mathcal{C}, \mathcal{F}, \mathcal{R}, \operatorname{ar})$ uma assinatura de primeira ordem. Uma **$\mathcal{L}(\sigma)$-estrutura** é um par $\mathcal{M} = (M, \cdot^{\mathcal{M}})$ em que $M \neq \emptyset$, $c^{\mathcal{M}} \in M$ para todo $c \in \mathcal{C}$, $f^{\mathcal{M}} \colon M^{\operatorname{ar}(f)} \to M$ para todo $f \in \mathcal{F}$ e $R^{\mathcal{M}} \subseteq M^{\operatorname{ar}(R)}$ para todo $R \in \mathcal{R}$. Duas estruturas $\mathcal{M}, \mathcal{N}$ são isomorfas se existe uma bijeção $h \colon M \to N$ que preserva todas as constantes, funções e relações em ambas as direções.

## Proposição

**Equivariância da avaliação de termos e geração de subestruturas.** Seja $h \colon \mathcal{M} \to \mathcal{N}$ um homomorfismo de $\mathcal{L}$-estruturas. Então, para todo termo $t(x_1, \dots, x_k)$ e toda tupla $(a_1, \dots, a_k) \in M^k$,
$$h\bigl(t^{\mathcal{M}}(a_1, \dots, a_k)\bigr) = t^{\mathcal{N}}\bigl(h(a_1), \dots, h(a_k)\bigr).$$
Em particular, a imagem $h(M)$ é o universo de uma subestrutura de $\mathcal{N}$, e para qualquer $X \subseteq M$ com $X \cup \mathcal{C}^{\mathcal{M}} \neq \emptyset$, a subestrutura gerada por $X$ é igual a $\{t^{\mathcal{M}}(\bar{a}) : t \in \mathrm{Term}(\sigma),\ \bar{a} \in X^{<\omega}\}$.

## Demonstração

Proceda por indução estrutural sobre o termo $t$. Se $t$ é uma variável $x_i$, então $h(x_i^{\mathcal{M}}(\bar{a})) = h(a_i) = x_i^{\mathcal{N}}(h(\bar{a}))$. Se $t$ é uma constante $c \in \mathcal{C}$, então $h(c^{\mathcal{M}}) = c^{\mathcal{N}}$ por definição de homomorfismo. Para o passo indutivo, suponha $t = f(t_1, \dots, t_n)$ e que a identidade vale para $t_1, \dots, t_n$. Usando a lei de homomorfismo para $f$ e a hipótese de indução em cada argumento, obtém-se
$$h\bigl(f^{\mathcal{M}}(t_1^{\mathcal{M}}(\bar{a}), \dots, t_n^{\mathcal{M}}(\bar{a}))\bigr) = f^{\mathcal{N}}\bigl(h(t_1^{\mathcal{M}}(\bar{a})), \dots, h(t_n^{\mathcal{M}}(\bar{a}))\bigr) = f^{\mathcal{N}}\bigl(t_1^{\mathcal{N}}(h(\bar{a})), \dots, t_n^{\mathcal{N}}(h(\bar{a}))\bigr).$$
O fechamento de $h(M)$ sob constantes e funções segue imediatamente dos casos $t = c$ e $t = f(x_1, \dots, x_n)$. Do mesmo modo, o conjunto $S$ de todos os valores de termos a partir de $X$ contém $X \cup \mathcal{C}^{\mathcal{M}}$, é fechado sob todo $f^{\mathcal{M}}$ pela formação de termos e está contido em toda subestrutura que contém $X$ por indução sobre a profundidade do termo.

## Exemplo resolvido

Seja $\sigma = \{c, f, R\}$ com uma constante $c$, uma função unária $f$ e uma relação binária $R$, e tome um universo finito fixo $M = \{0, 1, 2\}$ de tamanho 3. Para especificar uma $\mathcal{L}$-estrutura em $M$, escolhemos $c^{\mathcal{M}} \in M$ (3 escolhas), uma função unária $f^{\mathcal{M}} \colon M \to M$ ($3^3 = 27$ escolhas) e uma relação binária $R^{\mathcal{M}} \subseteq M^2$ ($2^{3^2} = 2^9 = 512$ escolhas). O número total de $\mathcal{L}$-estruturas rotuladas distintas em $M$ é $3 \cdot 27 \cdot 512 = 41472$. Se especificarmos em particular $c^{\mathcal{M}} = 0$ e $f^{\mathcal{M}}(x) = (x + 1) \bmod 3$, então a subestrutura gerada por $\emptyset$ avalia $c, f(c), f(f(c))$ como $0, 1, 2$, de modo que $\langle \emptyset \rangle_{\mathcal{M}} = M$ ela mesma.

## Contraexemplo

Um homomorfismo bijetor não precisa ser um isomorfismo quando há símbolos de relação presentes. Seja $\sigma = \{E\}$ com uma única relação binária, seja $\mathcal{M} = (\{0, 1\}, \emptyset)$ o grafo sem arestas sobre dois vértices e seja $\mathcal{N} = (\{0, 1\}, \{(0, 1)\})$ com uma aresta direcionada. A aplicação identidade $h(x) = x$ é uma bijeção e satisfaz trivialmente $(a, b) \in E^{\mathcal{M}} \implies (h(a), h(b)) \in E^{\mathcal{N}}$, logo $h$ é um homomorfismo bijetor; no entanto $(0, 1) \in E^{\mathcal{N}}$ enquanto $(0, 1) \notin E^{\mathcal{M}}$, então $h$ não reflete $E$ e não é um isomorfismo.

### Erro comum

Os estudantes frequentemente admitem o conjunto vazio $M = \emptyset$ como domínio de uma estrutura ou esquecem que os símbolos de relação não restringem as subestruturas. Na lógica de primeira ordem padrão, $M$ deve ser não vazio para que $\exists x\,(x = x)$ seja válido, e qualquer subconjunto não vazio fechado sob constantes e funções torna-se automaticamente uma subestrutura simplesmente ao intersectar cada $R^{\mathcal{M}}$ com $A^n$.

## Conceitos relacionados

Esta aula baseia-se em Sintaxe da lógica de primeira ordem e Relações, funções e partições. Ela fornece a base para Atribuições de variáveis e Imersões e subestruturas elementares.
