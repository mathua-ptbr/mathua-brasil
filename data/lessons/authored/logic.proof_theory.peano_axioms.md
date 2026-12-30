# Axiomas de Peano

Os axiomas de Peano fornecem uma caracterização de primeira ordem dos números naturais com zero, sucessor e adição e multiplicação. Na lógica matemática moderna, eles são geralmente apresentados em uma formulação de segunda ordem ou como a teoria de primeira ordem PA, cujo princípio de indução é um esquema de axiomas, um axioma de indução para cada fórmula da linguagem. A distinção é importante: a aritmética de Peano de segunda ordem é categórica e fixa o modelo padrão a menos de isomorfismo, enquanto a PA de primeira ordem tem modelos não padrão por compacidade e não pode provar sua própria consistência.

## Os axiomas e o esquema de indução

A assinatura da aritmética de primeira ordem é $\sigma_{\mathrm{PA}} = \{0, S, +, \cdot\}$ com a constante 0, o sucessor unário $S$ e as operações binárias $+$ e $\cdot$. Os axiomas básicos são:
1. $\forall x\;(S(x) \neq 0)$ (zero não é um sucessor).
2. $\forall x\,\forall y\;(S(x) = S(y) \to x = y)$ (o sucessor é injetor).
3. $\forall x\;(x + 0 = x)$.
4. $\forall x\,\forall y\;(x + S(y) = S(x + y))$.
5. $\forall x\;(x \cdot 0 = 0)$.
6. $\forall x\,\forall y\;(x \cdot S(y) = x \cdot y + x)$.
Algumas apresentações incluem os axiomas de ordem que definem $x \le y$ como $\exists z\,(x + z = y)$, e o esquema de indução é
$$[\varphi(0) \land \forall x\,(\varphi(x) \to \varphi(S(x)))] \to \forall x\,\varphi(x)$$
para toda fórmula $\varphi(x)$ da linguagem, com parâmetros permitidos. Em um fragmento finito, o esquema não é um único enunciado universal; cada escolha de $\varphi$ contribui com um axioma.

Os numerais são definidos recursivamente por $\overline{0} = 0$ e $\overline{n+1} = S(\overline{n})$. Os axiomas de Peano provam $\overline{m} + \overline{n} = \overline{m+n}$ e $\overline{m} \cdot \overline{n} = \overline{m \cdot n}$ por indução sobre $n$, e os dois primeiros axiomas implicam $\overline{m} = \overline{n}$ somente quando $m = n$. Assim, a aplicação $n \mapsto \overline{n}$ mergulha os números naturais metateóricos em todo modelo de PA como um segmento inicial, embora um modelo não padrão tenha elementos adicionais não denotados por nenhum numeral.

## Modelos padrão e não padrão

Uma $\mathcal{L}_{\mathrm{PA}}$-estrutura $\mathcal{M}$ que satisfaz PA é chamada de **modelo da aritmética**. No modelo padrão $\mathbb{N} = (\mathbb{N}, 0, S, +, \cdot)$, a indução vale para todos os subconjuntos, logo para todos os conjuntos definíveis, e todo elemento é um numeral. Um **modelo não padrão** de PA contém um elemento $c$ que é maior que todo numeral $\overline{n}$; o **tipo de ordem** do segmento do sistema padrão seguido de elementos não padrão é $\mathbb{N} + \mathbb{Z} \cdot q$ para uma ordem linear densa de cópias de $\mathbb{Z}$ com extremos omitidos. Tais modelos existem pelo teorema da compacidade: adicione uma constante nova $c$ e as sentenças $c > \overline{n}$ para todo numeral $n$; todo subconjunto finito é satisfeito em $\mathbb{N}$, então o conjunto todo tem um modelo, e esse modelo não pode satisfazer $c = \overline{n}$ para nenhum $n$ padrão.

A indução em um modelo não padrão se aplica apenas a conjuntos definíveis por uma fórmula de primeira ordem com parâmetros do modelo. Um subconjunto $X$ do domínio que contém 0 e é fechado sob $S$ não precisa conter todos os elementos, a menos que $X$ seja definível; é por isso que o esquema não colapsa os modelos não padrão. O **lema de transbordamento** (overspill) mostra que, se um conjunto definível contém numerais padrão arbitrariamente grandes, então ele contém um elemento não padrão.

## Aritmética recursiva e verificação finita

As definições recursivas de adição e multiplicação fazem de PA um ambiente natural para a computação primitiva recursiva. No modelo padrão, verifica-se $\overline{3} + \overline{4} = \overline{7}$ por quatro aplicações da recursão do sucessor, e $\overline{3} \cdot \overline{4} = \overline{12}$ distribuindo quatro cópias de 3. Em uma inspeção finita de um argumento de indução que vale em 0 e é preservado pelo sucessor, a propriedade vale em todo numeral $\overline{0}, \overline{1}, \dots, \overline{N}$, o que dá $N + 1$ instâncias. Como a indução é um esquema e não um único axioma, uma prova finita usa apenas finitas instâncias de indução; essa finitude é o que permite à numeração de Gödel representar a relação de prova dentro de PA.

## Definição

Seja $\mathcal{L}_{\mathrm{PA}} = \{0, S, +, \cdot\}$. Os **axiomas de Peano** são os axiomas básicos (1)-(6) acima juntamente com, para toda fórmula $\varphi(x, \bar{p})$ em $\mathcal{L}_{\mathrm{PA}}$, o axioma de indução
$$\bigl(\varphi(0, \bar{p}) \land \forall x\,(\varphi(x, \bar{p}) \to \varphi(S(x), \bar{p}))\bigr) \to \forall x\,\varphi(x, \bar{p}).$$
A teoria de primeira ordem $\mathrm{PA}$ é o conjunto de todas as sentenças da linguagem que são consequências lógicas desse conjunto de axiomas. Um **modelo $\omega$-não padrão** é um modelo de PA que não é isomorfo ao modelo padrão $\mathbb{N}$.

## Teorema

**Categoricidade da aritmética de segunda ordem e modelos não padrão da PA de primeira ordem.** (a) Todo modelo dos axiomas de Peano de segunda ordem com o axioma de indução pleno $\forall X\subseteq M\,(0 \in X \land \forall x\,(x \in X \to S(x) \in X) \to X = M)$ é isomorfo a $\mathbb{N}$. (b) Toda extensão $T$ consistente e recursivamente axiomatizada da PA de primeira ordem tem um modelo não padrão enumerável, e nenhuma teoria de primeira ordem com um modelo infinito é categórica em todas as cardinalidades infinitas.

## Prova

Para (a), seja $\mathcal{M}$ satisfazendo os axiomas de Peano de segunda ordem. Defina a cópia padrão $N \subseteq M$ como a interseção de todos os subconjuntos $X \subseteq M$ que contêm $0^{\mathcal{M}}$ e são fechados sob $S^{\mathcal{M}}$, que é um conjunto porque a indução de segunda ordem quantifica sobre todos os subconjuntos. Então $N$ satisfaz a indução e não contém nenhum elemento além das interpretações dos numerais: se $c \in M \setminus N$, o conjunto $N$ é não vazio, contém 0 e é fechado sob $S$, mas $N \neq M$, contradizendo a indução plena. O teorema da recursão dá um isomorfismo $n \mapsto 0^{\mathcal{M}}$ seguido de $n$ aplicações de $S^{\mathcal{M}}$, e a injetividade mais a ausência de outros elementos o torna bijetivo.

Para (b), seja $c$ uma constante nova e seja $T' = T \cup \{c > \overline{n} : n \in \mathbb{N}\}$. Todo subconjunto finito $F \subseteq T'$ menciona apenas finitos numerais, então escolher $c$ como um numeral maior que todos eles satisfaz $F$ no modelo padrão $\mathbb{N}$. Por compacidade, $T'$ tem um modelo $\mathcal{M}$; o elemento $c^{\mathcal{M}}$ não é um numeral porque $c > \overline{n}$ para todo $n$ padrão, logo $\mathcal{M}$ é não padrão. Aplicando Löwenheim-Skolem descendente obtém-se um tal modelo enumerável. O enunciado final segue porque, para qualquer cardinal infinito $\kappa \ge \aleph_0$, a compacidade com $\kappa$ constantes novas e axiomas de distinção produz modelos de cardinalidade pelo menos $\kappa$, então nenhuma teoria de primeira ordem pode ter um modelo único em toda cardinalidade infinita.

## Exemplo resolvido

Verifique em PA que $2 + 3 = 5$ usando os axiomas de recursão. Escreva $\overline{0} = 0$, $\overline{1} = S(0)$, $\overline{2} = S(S(0))$, $\overline{3} = S(S(S(0)))$ e $\overline{5} = S^5(0)$. Pelo axioma (4), $x + S(y) = S(x + y)$. Então
$$\overline{2} + \overline{3} = \overline{2} + S(\overline{2}) = S(\overline{2} + \overline{2}) = S^2(\overline{2} + \overline{1}) = S^3(\overline{2} + \overline{0}) = S^3(\overline{2}) = \overline{5}.$$
Cada passo usa uma instância de (3) ou (4), e o valor numérico final é $2 + 3 = 5$. Para uma verificação de contagem do esquema, suponha que um fragmento finito tenha $p = 4$ símbolos de predicado e $q = 6$ fórmulas usadas para instanciar a indução, com 5 axiomas básicos; adicionando um axioma de indução para cada um dos $p \cdot q = 24$ pares predicado-fórmula, obtém-se $5 + 24 = 29$ axiomas no total. No modelo padrão, a propriedade "está entre os primeiros $N$ números naturais" vale em 0 e sob o sucessor apenas até $N$, o que mostra por que a hipótese de indução deve quantificar sobre todos os $x$ em vez de sobre um intervalo limitado.

## Contraexemplo

O esquema de primeira ordem não implica o princípio de indução de segunda ordem. Seja $\mathcal{L}_{\mathrm{PA}}$ a linguagem da aritmética e adicione uma constante nova $c$; considere um modelo com domínio $\mathbb{N} \cup \{c\}$ em que $c$ se comporta como um elemento de cadeia de sucessores não padrão acima de todos os numerais e todas as operações são estendidas recursivamente. O subconjunto $X = \mathbb{N}$ contém 0 e é fechado sob o sucessor do modelo, mas $X \neq M$ porque $c \notin X$. Isso não viola o esquema de indução de primeira ordem porque $X$ não é definível por nenhuma fórmula de primeira ordem de PA; de fato, toda fórmula verdadeira para um numeral também é verdadeira para $c$ em uma extensão elementar adequada. Assim, a falha da indução para $X$ é consistente com toda instância de indução de primeira ordem.

### Erro comum

Os estudantes costumam dizer que PA é categórica porque o axioma de indução determina os números naturais. Apenas a formulação de segunda ordem com o axioma de indução pleno sobre todos os subconjuntos é categórica. Na PA de primeira ordem, a indução é restrita a subconjuntos definíveis, e a compacidade produz modelos não padrão contendo elementos maiores que todo numeral. Confundir as duas formulações leva a afirmações falsas como "PA prova todas as sentenças aritméticas verdadeiras" ou "todo modelo de PA é o modelo padrão".

## Conceitos relacionados

Esta aula se baseia em Prova por indução. Ela fornece a base para Representabilidade de funções recursivas e os teoremas da incompletude de Gödel.
