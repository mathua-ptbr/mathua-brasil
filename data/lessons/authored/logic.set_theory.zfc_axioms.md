# Axiomas de ZFC

A teoria dos conjuntos de Zermelo-Fraenkel com o Axioma da Escolha, escrita ZFC, é a teoria de primeira ordem padrão na qual quase toda a matemática moderna é formalizada. Sua linguagem tem um único símbolo de relação binária $\in$, e todo objeto matemático — números, funções, relações, espaços e estruturas — é codificado como um conjunto. Os axiomas são escolhidos para bloquear os paradoxos clássicos da compreensão ingênua, mantendo fechamento suficiente para construir o universo conjuntista por meio da hierarquia cumulativa. ZFC não é categórica: pelo teorema de Löwenheim-Skolem ela tem modelos enumeráveis, e por forcing tem modelos com aritmética cardinal diferente.

## Extensionalidade e a compreensão ingênua evitada

O **Axioma da Extensionalidade** afirma que os conjuntos são determinados por seus elementos:
$$\forall x\,\forall y\,\bigl(\forall z\,(z \in x \leftrightarrow z \in y) \to x = y\bigr).$$
Ele identifica conjuntos coextensionais e descarta urelementos ou múltiplos conjuntos vazios na teoria pura. A compreensão ingênua, em vez disso, afirmaria que para toda fórmula $\varphi(z)$ existe um conjunto $y = \{z : \varphi(z)\}$, o que leva ao paradoxo de Russell com $\varphi(z) \equiv z \notin z$: se $R = \{z : z \notin z\}$, então $R \in R \leftrightarrow R \notin R$. ZFC substitui a compreensão irrestrita pelo esquema de Separação restrito a um conjunto existente:
$$\forall a\,\exists b\,\forall z\,\bigl(z \in b \leftrightarrow (z \in a \land \varphi(z))\bigr),$$
para cada fórmula $\varphi(z)$ que não contenha $b$ livre. A restrição $z \in a$ é essencial; ela impede a construção do conjunto universal.

## Pareamento, uniões, conjuntos das partes e substituição

As construções finitas vêm de quatro axiomas. O **Pareamento** diz que para quaisquer $a, b$ existe um conjunto $\{a, b\}$ contendo exatamente eles, e com a Separação formam-se singletons e pares ordenados; o **Axioma da União** diz que todo conjunto $a$ tem uma união $\bigcup a = \{z : \exists y\,(y \in a \land z \in y)\}$. O **Axioma do Conjunto das Partes** fornece $\mathcal{P}(a) = \{z : z \subseteq a\}$ para todo conjunto $a$. O **esquema de Substituição** diz que para toda fórmula $\varphi(x, y)$ que define uma função sobre um conjunto $a$, o conjunto imagem $\{y : \exists x \in a\,\varphi(x, y)\}$ existe. A Substituição é estritamente mais forte que a Separação na presença dos outros axiomas e é necessária para mostrar que toda boa ordenação é isomorfa a um ordinal de von Neumann.

Combinatoriamente, para conjuntos finitos o conjunto das partes tem $2^n$ elementos quando $|a| = n$, e o produto cartesiano $a \times b$ tem $|a| \cdot |b|$ elementos. Para uma união finita de dois conjuntos, $|a \cup b| = |a| + |b| - |a \cap b|$. Essas regras de contagem são as sombras finitas da aritmética cardinal geral estudada mais adiante.

## Fundação, infinito e escolha

O **Axioma do Infinito** afirma a existência de um conjunto indutivo contendo $\emptyset$ e fechado sob $x \mapsto x \cup \{x\}$, produzindo o conjunto dos números naturais de von Neumann $\omega$. O **Axioma da Fundação** (regularidade) afirma que todo conjunto não vazio tem um elemento $\in$-minimal:
$$\forall a\,\bigl(a \neq \emptyset \to \exists x \in a\,\forall y \in a\,(y \notin x)\bigr).$$
Juntamente com o Pareamento, isso implica que nenhum conjunto é elemento de si mesmo e que não há $\in$-cadeias descendentes infinitas $x_0 \ni x_1 \ni x_2 \ni \cdots$, de modo que o universo é estratificado pela hierarquia cumulativa $V_0 = \emptyset$, $V_{\alpha+1} = \mathcal{P}(V_\alpha)$ e $V_\lambda = \bigcup_{\alpha < \lambda} V_\alpha$ nos limites. O **Axioma da Escolha** afirma que toda família de conjuntos não vazios tem uma função de escolha, equivalentemente todo conjunto pode ser bem ordenado, e ele completa a lista para ZFC. O esquema de axiomas de Separação e Substituição, juntamente com os axiomas fixos de Extensionalidade, Pareamento, União, Conjunto das Partes, Infinito e Fundação, são coletivamente chamados de ZF; escolher AC acrescenta o axioma final.

## Definição

A teoria **ZFC** na linguagem $\{\in\}$ consiste em: Extensionalidade; Pareamento; União; Conjunto das Partes; Infinito; Fundação; o esquema completo de Separação para todas as fórmulas $\varphi$; o esquema completo de Substituição para todas as fórmulas $\varphi$; e o Axioma da Escolha. Um **modelo de ZFC** é uma estrutura $(M, E)$ que satisfaz todo axioma, onde $E$ interpreta $\in$. A **hierarquia cumulativa** é definida por recursão transfinita como $V_0 = \emptyset$, $V_{\alpha+1} = \mathcal{P}(V_\alpha)$ e $V_\lambda = \bigcup_{\alpha < \lambda} V_\alpha$ para ordinais limite $\lambda$; um **conjunto** em ZFC é um elemento de algum $V_\alpha$.

## Teorema

**Consequências básicas de ZFC.** Em ZFC:
1. Não existe conjunto universal: $\neg\exists u\,\forall x\,(x \in u)$.
2. Para todo conjunto $a$ existe um único conjunto par ordenado $\langle a, b\rangle$ e o produto cartesiano $a \times b$ existe.
3. Toda boa ordenação é isomorfa a um único ordinal de von Neumann.
4. O Axioma da Escolha é equivalente sobre ZF ao Lema de Zorn e ao Princípio da Boa Ordenação.
5. A hierarquia cumulativa esgota o universo: todo conjunto pertence a algum $V_\alpha$.

## Demonstração

(1) Se existisse um conjunto universal $u$, a Separação com a fórmula $z \notin z$ daria $R = \{z \in u : z \notin z\}$. Como $u$ contém todo conjunto, $R$ é um conjunto e $R \in u$; então $R \in R \leftrightarrow R \notin R$, uma contradição. Assim, a compreensão deve ser limitada por um conjunto existente.

(2) O **par ordenado de Kuratowski** é $\langle a, b\rangle = \{\{a\}, \{a, b\}\}$. O Pareamento constrói os dois conjuntos internos e depois o par externo, e $a \times b = \{z \in \mathcal{P}(\mathcal{P}(a \cup b)) : \exists x \in a\,\exists y \in b\,z = \langle x, y\rangle\}$ existe por Separação e Conjunto das Partes. A propriedade definidora $\langle a, b\rangle = \langle c, d\rangle \leftrightarrow (a = c \land b = d)$ segue da Extensionalidade verificando se $a = b$.

(3) Seja $(A, <)$ uma boa ordenação. Defina por recursão transfinita a função $f(\alpha)$ que envia o ordinal $\alpha$ ao menor elemento de $A$ ainda não presente na imagem; a Substituição garante que a imagem é um conjunto, e a Fundação mais a boa fundamentação fornecem um ordinal $\theta$ onde a recursão se estabiliza, produzindo um isomorfismo de ordem $f \colon \theta \to A$. A unicidade segue porque quaisquer dois ordinais são comparáveis e um isomorfismo entre ordinais é a identidade no segmento inicial.

(4) Para ver que AC implica o Lema de Zorn, seja $(P, \le)$ um conjunto parcialmente ordenado no qual toda cadeia tem um limitante superior. Suponha que $P$ não tenha elemento maximal. Por AC, fixe uma função de escolha $c$ que associa a cada cadeia $C \in \mathcal{P}(P)$ um elemento de $P$ estritamente acima de $C$ (usando o limitante superior e a maximalidade). A recursão transfinita constrói uma cadeia estritamente crescente $x_0 < x_1 < \cdots$ indexada por todos os ordinais, contradizendo a Substituição e a Fundação (não há injeção da classe própria dos ordinais em um conjunto). Reciprocamente, Zorn aplicado ao conjunto parcialmente ordenado das funções de escolha parciais ordenadas por extensão, onde as cadeias têm uniões como limitantes superiores, produz uma função de escolha parcial maximal, que deve ter como domínio a família inteira.

(5) A Fundação fornece o $\in$-posto de cada conjunto recursivamente; a indução transfinita sobre o posto mostra $x \in V_{\mathrm{rank}(x)+1}$, de modo que todo conjunto aparece em algum estágio. Os detalhes usam a Substituição para formar a função de posto sobre o fecho transitivo de um conjunto.

## Exemplo resolvido

Construa os primeiros ordinais de von Neumann: $0 = \emptyset$, $1 = \{0\} = \{\emptyset\}$, $2 = \{0, 1\} = \{\emptyset, \{\emptyset\}\}$, $3 = \{0, 1, 2\}$. Cada ordinal $n$ tem exatamente $n$ elementos, e seu conjunto das partes satisfaz $|\mathcal{P}(n)| = 2^n$; para $n = 4$ o conjunto das partes tem $2^4 = 16$ elementos. Se $a$ tem 12 elementos e $b$ tem 9 elementos com $|a \cap b| = 4$, então $|a \cup b| = 12 + 9 - 4 = 17$. O produto cartesiano $a \times b$ tem $12 \cdot 9 = 108$ pares ordenados. Para uma contagem de estágios ordinais, os ordinais de von Neumann $0, 1, 2, \dots, n$ são $n + 1$ ordinais distintos e sua união $\bigcup (n+1) = n$. Essas contagens ilustram por que Pareamento, União e Conjunto das Partes produzem conjuntos finitos com os tamanhos esperados sem invocar a Escolha.

## Contraexemplo

Sem a restrição na Separação, ou com um axioma de Compreensão irrestrita, a teoria é inconsistente pelo paradoxo de Russell: $R = \{x : x \notin x\}$ fornece tanto $R \in R$ quanto $R \notin R$. Uma falha mais sutil mostra que a Fundação não é redundante para a consistência dos outros axiomas na presença da Anti-Fundação: se um conjunto $x$ satisfaz $x = \{x\}$, então $\{x\}$ é um conjunto não vazio sem elemento $\in$-minimal porque $x \in x$. Modelos de ZFC menos a Fundação, como a anti-fundação de Aczel, permitem tais conjuntos auto-membros, de modo que a Fundação genuinamente exclui a pertinência cíclica. Além disso, substituir a Substituição apenas pela Separação produz teorias mais fracas que não conseguem provar o isomorfismo entre uma boa ordenação arbitrária e um ordinal de von Neumann, demonstrando que a Substituição não é derivável dos demais axiomas de ZF.

### Erro comum

Um erro comum é escrever a Separação como $\exists b\,\forall z\,(z \in b \leftrightarrow \varphi(z))$ sem a condição $z \in a$. Isso é a Compreensão irrestrita e é inconsistente pelo paradoxo de Russell. Em ZFC, a Separação sempre toma uma fórmula $\varphi$ e um conjunto $a$ já construído e produz o subconjunto $\{z \in a : \varphi(z)\}$; todo uso de "o conjunto de todos os $x$ tais que..." deve ser justificado por um conjunto limitante vindo de um axioma como Conjunto das Partes, União, Pareamento ou Substituição.

## Conceitos relacionados

Esta aula se baseia em Operações com conjuntos e Ordens parciais. Ela fornece a base para Ordinais e boa ordenação, Aritmética cardinal de conjuntos e o Axioma da Escolha.
