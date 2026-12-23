> Conteúdo obtido de [Discrete Mathematics: An Open Introduction, 3rd ed](https://discrete.openmathbooks.org/dmoi3/sec_gt-intro.html) de Oscar Levin, CC BY-SA 4.0

# Noções Básicas de Teoria dos Grafos

##  Seção 4.1 Definições

######  Investigue!

Quais (se houver algum) dos grafos abaixo são iguais?

![Cinco vértices em duas linhas, com cada vértice de cima conectado a cada vértice de baixo](/diagrams/graphs/sec_gt-intro-2-2-1.svg)
![Cinco vértices em um pentágono, cada um conectado aos seus dois vizinhos](/diagrams/graphs/sec_gt-intro-2-2-2.svg)
![Cinco vértices em um losango com um no meio](/diagrams/graphs/sec_gt-intro-2-2-3.svg)
![Cinco vértices em um pentágono, unidos como uma estrela de cinco pontas](/diagrams/graphs/sec_gt-intro-2-2-4.svg)
![Cinco vértices, com o vértice central unido a todos os quatro vértices externos](/diagrams/graphs/sec_gt-intro-2-2-5.svg)

Os grafos acima não têm rótulos. Normalmente pensamos em um grafo como tendo um conjunto específico de vértices. Quais (se houver algum) dos grafos abaixo são iguais?

![Seis vértices rotulados em duas linhas, unidos como dois quadrados que se cruzam](/diagrams/graphs/sec_gt-intro-2-4-1.svg)
![Seis vértices rotulados em duas linhas, unidos como dois quadrados adjacentes](/diagrams/graphs/sec_gt-intro-2-4-2.svg)
![Seis vértices rotulados em duas linhas, com os rótulos do meio trocados](/diagrams/graphs/sec_gt-intro-2-4-3.svg)
![Seis vértices rotulados em duas linhas, usando rótulos v](/diagrams/graphs/sec_gt-intro-2-4-4.svg)

Na verdade, todos os grafos que vimos acima são apenas _desenhos_ de grafos. Um grafo é realmente um objeto matemático abstrato que consiste em dois conjuntos \(V\) e \(E\), onde \(E\) é um conjunto de subconjuntos de 2 elementos de \(V\text{.}\) Os grafos abaixo são iguais ou diferentes?

Grafo 1:

\(V = \{a, b, c, d, e\}\text{,}\)

\(E = \{\{a,b\}, \{a, c\}, \{a,d\}, \{a,e\}, \{b,c\}, \{d,e\}\}\text{.}\)

Grafo 2:

\(V = \{v_1, v_2, v_3, v_4, v_5\}\text{,}\)

\(E = \{\{v_1, v_3\}, \{v_1, v_5\}, \{v_2, v_4\}, \{v_2, v_5\}, \{v_3, v_5\}, \{v_4, v_5\}\}\text{.}\)

Antes de começarmos a estudar grafos, precisamos concordar sobre o que é um grafo. Embora quase sempre pensemos em grafos como figuras (pontos conectados por linhas), isso é bastante ambíguo. As linhas precisam ser retas? Importa o comprimento das linhas ou o tamanho dos pontos? Pode haver duas linhas conectando o mesmo par de pontos? Uma linha pode conectar três pontos?

A maneira como evitamos ambiguidades na matemática é fornecer _definições_ concretas e rigorosas. Elaborar boas definições não é fácil, mas é incrivelmente importante. A definição é o ponto de partida acordado a partir do qual todas as verdades da matemática prosseguem. Existe um grafo sem arestas? Temos que olhar para a definição para ver se isso é possível.

Queremos que nossa definição seja precisa e sem ambiguidade, mas também deve concordar com nossa intuição sobre os objetos que estamos estudando. Ela precisa ser útil: _poderíamos_ definir um grafo como um mamífero de seis patas, mas isso não nos permitiria resolver nenhum problema sobre pontes. Em vez disso, aqui está a definição (agora) padrão de um grafo.

### Definição de Grafo.

Um grafo é um par ordenado \(G = (V, E)\) que consiste em um conjunto não vazio \(V\) (chamado de vértices) e um conjunto \(E\) (chamado de arestas) de subconjuntos de dois elementos de \(V\text{.}\)

Estranho. Em nenhum lugar da definição se fala de pontos ou linhas. A partir da definição, um grafo poderia ser

$$
(\{a,b,c,d\}, \{\{a,b\}, \{a,c\}, \{b,c\}, \{b,d\}, \{c,d\}\})\text{.}
$$

Aqui temos um grafo com quatro vértices (as letras \(a, b, c, d\)) e cinco arestas (os pares \(\{a,b\}, \{a,c\}, \{b,c\}, \{b,d\}, \{c,d\})\)).

Olhar para conjuntos e conjuntos de conjuntos de 2 elementos é difícil de processar. É por isso que frequentemente desenhamos uma representação desses conjuntos. Colocamos um ponto para cada vértice e conectamos dois pontos com uma linha precisamente quando esses dois vértices formam um dos subconjuntos de 2 elementos em nosso conjunto de arestas. Assim, uma maneira de desenhar o grafo descrito acima é esta:

![Quatro vértices em um quadrado, com arestas na borda e uma diagonal](/diagrams/graphs/sec_gt-intro-9.svg)

No entanto, também poderíamos ter desenhado o grafo de forma diferente. Por exemplo, qualquer um destes:

![O mesmo grafo desenhado com uma disposição diferente dos vértices](/diagrams/graphs/sec_gt-intro-11-1.svg)
![O mesmo grafo desenhado como uma linha com duas arestas curvas que se cruzam](/diagrams/graphs/sec_gt-intro-11-2.svg)

Devemos ter cuidado com o que significa dois grafos serem "o mesmo". Na verdade, dada a nossa definição, isso é fácil: os conjuntos de vértices são iguais? Os conjuntos de arestas são iguais? Sabemos o que significa dois conjuntos serem iguais, e grafos nada mais são do que um par de dois tipos especiais de conjuntos.

###  Exemplo 4.1.1.

Os grafos abaixo são iguais?

$$
G_1 = (\{a,b,c\}, \{\{a,b\}, \{b,c\}\}); \qquad G_2 = (\{a,b,c\}, \{\{a,c\}, \{c, b\}\})\text{.}
$$

Mesmo que dois grafos não sejam _iguais_, eles podem ser _basicamente_ os mesmos. Os grafos do exemplo anterior poderiam ser desenhados assim:

![Dois grafos de três vértices desenhados como linhas, mostrando o mesmo caminho com rótulos diferentes](/diagrams/graphs/sec_gt-intro-15.svg)

Grafos que são basicamente os mesmos (mas talvez não iguais) são chamados de isomorfos. Daremos uma definição precisa desse termo após um exemplo rápido:

###  Exemplo 4.1.2.

Considere os grafos:

$$
G_1 = (V_1, E_1) \text{ onde }
V_1 = \{a, b, c\} \text{ e } E_1 = \{\{a,b\}, \{a,c\}, \{b,c\}\};
$$ $$
G_2 = (V_2, E_2) \text{ onde }
V_2 = \{u,v,w\} \text{ e }E_2 = \{\{u,v\}, \{u,w\}, \{v,w\}\}.
$$

![Um triângulo com vértices a, b e c](/diagrams/graphs/sec_gt-intro-17-2-2-1.svg)
![Um triângulo com vértices u, v e w](/diagrams/graphs/sec_gt-intro-17-2-2-2.svg)

Esses grafos são iguais?

Intuitivamente, grafos são isomorfos se são basicamente os mesmos, ou melhor ainda, se são os mesmos exceto pelos nomes dos vértices. Para tornar preciso o conceito de renomear vértices, damos as seguintes definições:

### Grafos Isomorfos.

Um isomorfismo entre dois grafos \(G_1\) e \(G_2\) é uma bijeção \(f:V_1 \to V_2\) entre os vértices dos grafos tal que \(\{a,b\}\) é uma aresta em \(G_1\) se e somente se \(\{f(a), f(b)\}\) é uma aresta em \(G_2\text{.}\)

Dois grafos são isomorfos se existe um isomorfismo entre eles. Nesse caso, escrevemos \(G_1 \cong G_2\text{.}\)

Um isomorfismo é simplesmente uma função que renomeia os vértices. Ela deve ser uma bijeção para que cada vértice receba um novo nome. Esses vértices recém-nomeados devem estar conectados por arestas precisamente quando estavam conectados por arestas com seus nomes antigos.

###  Exemplo 4.1.3.

Decida se os grafos \(G_1 = (V_1, E_1)\) e \(G_2 = (V_2, E_2)\) são iguais ou isomorfos.

\(V_1 = \{a,b,c,d\}\text{,}\) \(E_1 = \{\{a,b\}, \{a,c\}, \{a,d\}, \{c,d\}\}\)

\(V_2 = \{a,b,c,d\}\text{,}\) \(E_2 = \{\{a,b\}, \{a,c\}, \{b,c\}, \{c,d\}\}\)

![O primeiro grafo de quatro vértices desenhado como um losango](/diagrams/graphs/sec_gt-intro-21-3-4-1.svg)
![O segundo grafo de quatro vértices desenhado como um losango](/diagrams/graphs/sec_gt-intro-21-3-4-2.svg)

Às vezes falaremos sobre um grafo com um nome especial (como \(K_n\) ou o _grafo de Petersen_) ou talvez desenharemos um grafo sem nenhum rótulo. Nesse caso, estamos realmente nos referindo a _todos_ os grafos isomorfos a qualquer cópia desse grafo em particular. Uma coleção de grafos isomorfos é frequentemente chamada de classe de isomorfismo.  1

Isso não é diferente da geometria, onde podemos ter mais de uma cópia de um triângulo em particular. Lá, em vez de _isomorfos_, dizemos _congruentes_.

Existem outras relações entre grafos que nos interessam, além da igualdade e do isomorfismo. Por exemplo, compare o seguinte par de grafos:

![Um grafo completo em seis vértices desenhado como um hexágono](/diagrams/graphs/sec_gt-intro-24-1.svg)
![Um grafo completo em quatro vértices desenhado como um losango](/diagrams/graphs/sec_gt-intro-24-2.svg)

Esses definitivamente não são isomorfos, mas observe que o grafo à direita parece que pode ser parte do grafo à esquerda, especialmente se o desenharmos assim:

![O grafo de seis vértices com um subgrafo de quatro vértices destacado](/diagrams/graphs/sec_gt-intro-26.svg)

Gostaríamos de dizer que o grafo menor é um _subgrafo_ do maior.

Devemos dar uma definição cuidadosa disso. Na verdade, existem duas noções razoáveis para o que um subgrafo deve significar.

### Subgrafos.

Dizemos que \(G' = (V', E')\) é um subgrafo de \(G = (V, E)\text{,}\) e escrevemos \(G' \subseteq G\text{,}\) desde que \(V' \subseteq V\) e \(E' \subseteq E\text{.}\)

Dizemos que \(G' = (V', E')\) é um subgrafo induzido de \(G = (V, E)\) desde que \(V' \subseteq V\) e toda aresta em \(E\) cujos vértices ainda estão em \(V'\) também seja uma aresta em \(E'\text{.}\)

Observe que todo subgrafo induzido também é um subgrafo comum, mas não o contrário. Pense em um subgrafo como o resultado de excluir alguns vértices e arestas do grafo maior. Para que o subgrafo seja um subgrafo induzido, ainda podemos excluir vértices, mas agora só excluímos as arestas que incluíam os vértices excluídos.

###  Exemplo 4.1.4.

Considere os grafos:

![O grafo grande G1 em seis vértices](/diagrams/graphs/sec_gt-intro-31-1-2-1.svg)
![O subgrafo induzido G2](/diagrams/graphs/sec_gt-intro-31-1-2-2.svg)
![Um subgrafo G3 que exclui uma aresta além de vértices](/diagrams/graphs/sec_gt-intro-31-1-2-3.svg)
![Um grafo G4 que não é um subgrafo de G1](/diagrams/graphs/sec_gt-intro-31-1-2-4.svg)

Aqui tanto \(G_2\) quanto \(G_3\) são subgrafos de \(G_1\text{.}\) Mas apenas \(G_2\) é um subgrafo _induzido_. Toda aresta em \(G_1\) que conecta vértices em \(G_2\) também é uma aresta em \(G_2\text{.}\) Em \(G_3\text{,}\) a aresta \(\{a,b\}\) está em \(E_1\) mas não em \(E_3\text{,}\) mesmo que os vértices \(a\) e \(b\) estejam em \(V_3\text{.}\)

O grafo \(G_4\) NÃO é um subgrafo de \(G_1\text{,}\) mesmo que pareça que tudo o que fizemos foi remover o vértice \(e\text{.}\) A razão é que em \(E_4\) temos a aresta \(\{c,f\}\), mas esta não é um elemento de \(E_1\text{,}\) então não temos o necessário \(E_4 \subseteq E_1\text{.}\)

Voltemos a algumas definições básicas de teoria dos grafos. Observe que todos os grafos que desenhamos acima têm a propriedade de que nenhum par de vértices está conectado mais de uma vez, e nenhum vértice está conectado a si mesmo. Grafos como esses são às vezes chamados de simples, embora nós os chamaremos apenas de _grafos_. Isso porque nossa definição de grafo diz que as arestas formam um conjunto de subconjuntos de 2 elementos dos vértices. Lembre-se de que não faz sentido dizer que um conjunto contém um elemento mais de uma vez. Portanto, nenhum par de vértices pode ser conectado por uma aresta mais de uma vez. Além disso, como cada aresta deve ser um conjunto contendo dois vértices, não podemos ter um único vértice conectado a si mesmo por uma aresta.

Dito isso, há momentos em que queremos considerar arestas duplas (ou mais) e laços de aresta única. Por exemplo, o "grafo" que desenhamos para o problema das Pontes de Königsberg tinha arestas duplas porque realmente existem duas pontes conectando uma ilha específica à margem próxima. Chamaremos esses objetos de multigrafos. Este é um bom nome: um _multiconjunto_ é um conjunto no qual podemos incluir um único elemento várias vezes.

Os grafos acima também são conexos: você pode ir de qualquer vértice a qualquer outro vértice seguindo algum caminho de arestas. Um grafo que não é conexo pode ser pensado como dois grafos separados desenhados próximos um do outro. Por exemplo, o grafo a seguir NÃO é conexo porque não há caminho de \(a\) a \(b\text{:}\)

![Um grafo formado por dois componentes separados em forma de losango, rotulados a à esquerda e b à direita](/diagrams/graphs/ex-gt-non-connected.svg)

Vértices em um grafo nem sempre têm arestas entre eles. Se adicionarmos todas as arestas possíveis, o grafo resultante é chamado de completo. Ou seja, um grafo é completo se todo par de vértices está conectado por uma aresta. Como um grafo é determinado completamente por quais vértices são adjacentes a quais outros vértices, existe apenas um grafo completo com um dado número de vértices. Damos a esses um nome especial: \(K_n\) é o grafo completo em \(n\) vértices.

Cada vértice em \(K_n\) é adjacente a \(n-1\) outros vértices. Chamamos o número de arestas que partem de um dado vértice de grau desse vértice. Então todo vértice em \(K_n\) tem grau \(n-1\text{.}\) Quantas arestas \(K_n\) tem? Alguém poderia pensar que a resposta deveria ser \(n(n-1)\text{,}\) já que contamos \(n-1\) arestas \(n\) vezes (uma para cada vértice). No entanto, cada aresta é incidente a 2 vértices, então contamos cada aresta exatamente duas vezes. Assim, há \(n(n-1)/2\) arestas em \(K_n\text{.}\) Alternativamente, podemos dizer que há \({n \choose 2}\) arestas, já que para desenhar uma aresta devemos escolher 2 dos \(n\) vértices.

Em geral, se conhecemos os graus de todos os vértices em um grafo, podemos encontrar o número de arestas. A soma dos graus de todos os vértices será sempre o _dobro_ do número de arestas, já que cada aresta contribui para o grau de dois vértices. Observe que isso significa que a soma dos graus de todos os vértices em qualquer grafo deve ser par!

Este é o nosso primeiro exemplo de um resultado geral sobre todos os grafos. Parece inofensivo o suficiente, mas o usaremos para provar todos os tipos de outras afirmações. Então vamos dar-lhe um nome e enunciá-lo formalmente.

###  Lema 4.1.5. Lema do Aperto de Mãos.

Em qualquer grafo, a soma dos graus dos vértices do grafo é sempre o dobro do número de arestas.

O lema do aperto de mãos 2

Um _lema_ é uma afirmação matemática que é principalmente importante por ser usada para estabelecer outros resultados.

é às vezes chamado de _fórmula da soma dos graus_, e pode ser escrito simbolicamente como

$$
\sum_{v\in V} d(v) = 2e\text{.}
$$

Aqui estamos usando a notação \(d(v)\) para o grau do vértice \(v\text{.}\)

Um uso do lema é realmente encontrar o número de arestas em um grafo. Para fazer isso, você deve receber a sequência de graus do grafo (ou ser capaz de encontrá-la a partir de outras informações). Esta é uma lista de cada grau de cada vértice do grafo, geralmente escrita em ordem não crescente.

###  Exemplo 4.1.6.

Quantos vértices e arestas um grafo deve ter se sua sequência de graus é

$$
(4, 4, 3, 3, 3, 2, 1)\text{?}
$$

O lema do aperto de mãos também nos diz o que não é possível.

###  Exemplo 4.1.7.

Em um seminário de matemática recente, 9 matemáticos se cumprimentaram apertando as mãos. É possível que cada matemático tenha apertado a mão de exatamente 7 pessoas no seminário?

Podemos generalizar o exemplo anterior para obter a seguinte proposição. 3

Uma proposição é uma afirmação geral em matemática, semelhante a um teorema, embora geralmente de menor importância.

###  Proposição 4.1.8.

Em qualquer grafo, o número de vértices com grau ímpar deve ser par.

### Prova.

Suponha que houvesse um grafo com um número ímpar de vértices com grau ímpar. Então a soma dos graus no grafo seria ímpar, o que é impossível, pelo lema do aperto de mãos.

Consideraremos outras aplicações do lema do aperto de mãos nos exercícios.

Uma definição final: dizemos que um grafo é bipartido se os vértices podem ser divididos em dois conjuntos, \(A\) e \(B\text{,}\) sem que dois vértices em \(A\) sejam adjacentes e sem que dois vértices em \(B\) sejam adjacentes. Os vértices em \(A\) podem ser adjacentes a alguns ou a todos os vértices em \(B\text{.}\) Se cada vértice em \(A\) é adjacente a todos os vértices em \(B\text{,}\) então o grafo é um grafo bipartido completo, e recebe um nome especial: \(K_{m,n}\text{,}\) onde \(|A| = m\) e \(|B| = n\text{.}\) O grafo no quebra-cabeça das casas e serviços é \(K_{3,3}\text{.}\)

### Grafos Nomeados.

Alguns grafos são usados mais do que outros e recebem nomes especiais.

\(K_n\)

O grafo completo em \(n\) vértices.

![O grafo completo K5](/diagrams/graphs/sec_gt-intro-50-11-1.svg)

\(K_{m,n}\)

O grafo bipartido completo com conjuntos de \(m\) e \(n\) vértices.

![O grafo bipartido completo K2,3](/diagrams/graphs/sec_gt-intro-50-11-2.svg)

\(C_n\)

O ciclo em \(n\) vértices, apenas um grande laço.

![O ciclo C6](/diagrams/graphs/sec_gt-intro-50-11-3.svg)

\(P_n\)

O caminho em \(n+1\) vértices (portanto \(n\) arestas), apenas um longo caminho.

![O caminho P5 em seis vértices](/diagrams/graphs/sec_gt-intro-50-11-4.svg)

### Definições de Teoria dos Grafos.

Há muitas definições para acompanhar na teoria dos grafos. Aqui está um glossário dos termos que já usamos e que logo encontraremos.

Grafo

Uma coleção de vértices, alguns dos quais estão conectados por arestas. Mais precisamente, um par de conjuntos \(V\) e \(E\), onde \(V\) é um conjunto de vértices e \(E\) é um conjunto de subconjuntos de 2 elementos de \(V\text{.}\)

Adjacente

Dois vértices são adjacentes se estão conectados por uma aresta. Duas arestas são adjacentes se compartilham um vértice.

Grafo bipartido

Um grafo para o qual é possível dividir os vértices em dois conjuntos disjuntos de modo que não haja arestas entre dois vértices quaisquer do mesmo conjunto.

Grafo bipartido completo

Um grafo bipartido para o qual todo vértice do primeiro conjunto é adjacente a todo vértice do segundo conjunto.

Grafo completo

Um grafo no qual todo par de vértices é adjacente.

Conexo

Um grafo é conexo se existe um caminho de qualquer vértice a qualquer outro vértice.

Número cromático

O número mínimo de cores necessário em uma coloração própria de vértices do grafo.

Ciclo

Um caminho (veja abaixo) que começa e termina no mesmo vértice, mas não contém nenhum outro vértice repetido.

Grau de um vértice

O número de arestas incidentes a um vértice.

Caminho euleriano

Um percurso que usa cada aresta exatamente uma vez.

Circuito euleriano

Um caminho euleriano que começa e termina no mesmo vértice.

Multigrafo

Um multigrafo é como um grafo, mas pode conter múltiplas arestas entre dois vértices, bem como laços de aresta única (ou seja, uma aresta de um vértice a si mesmo).

Caminho

Um caminho é um percurso que não repete nenhum vértice (ou aresta), exceto talvez o primeiro e o último. Se um caminho começa e termina no mesmo vértice, ele é chamado de ciclo.

Planar

Um grafo que pode ser desenhado (no plano) sem que nenhuma aresta se cruze.

Subgrafo

Dizemos que \(H\) é um subgrafo de \(G\) se todo vértice e aresta de \(H\) também é um vértice ou aresta de \(G\text{.}\) Dizemos que \(H\) é um subgrafo induzido de \(G\) se todo vértice de \(H\) é um vértice de \(G\) e cada par de vértices em \(H\) é adjacente em \(H\) se e somente se são adjacentes em \(G\text{.}\)

Árvore

Um grafo conexo sem ciclos. (Se removermos a exigência de que o grafo seja conexo, o grafo é chamado de floresta.) Os vértices em uma árvore com grau 1 são chamados de folhas.

Coloração de vértices

Uma atribuição de cores a cada um dos vértices de um grafo. Uma coloração de vértices é própria se vértices adjacentes são sempre coloridos de forma diferente.

Percurso

Uma sequência de vértices tal que vértices consecutivos (na sequência) são adjacentes (no grafo). Um percurso no qual nenhuma aresta é repetida é chamado de trilha, e uma trilha na qual nenhum vértice é repetido (exceto possivelmente o primeiro e o último) é chamada de caminho.
