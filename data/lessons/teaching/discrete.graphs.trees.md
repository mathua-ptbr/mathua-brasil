> Conteúdo obtido de [Discrete Mathematics: An Open Introduction, 3rd ed](https://discrete.openmathbooks.org/dmoi3/sec_trees.html) por Oscar Levin, CC BY-SA 4.0

# Árvores

##  Seção 4.2 Árvores

######  Investigue!

Considere o grafo desenhado abaixo.

  1. Encontre um subgrafo com o menor número de arestas que ainda seja conexo e contenha todos os vértices.

  2. Encontre um subgrafo com o maior número de arestas que não contenha nenhum ciclo.

  3. O que você observa sobre o número de arestas nos seus exemplos acima? Isso é coincidência?

Uma abordagem muito útil e comum para estudar teoria dos grafos é restringir o foco a grafos de um tipo particular. Por exemplo, você poderia tentar entender de verdade apenas grafos completos ou apenas grafos bipartidos, em vez de tentar entender todos os grafos em geral. É isso que faremos agora, olhando para as _árvores_. Esperamos que, ao final desta seção, tenhamos uma melhor compreensão dessa classe de grafos e também entendamos por que ela é importante o suficiente para merecer uma seção própria.

### Definição de uma árvore.

Uma árvore é um grafo conexo que não contém ciclos. 4

Às vezes isso é enunciado como "uma árvore é um grafo acíclico conexo"; "acíclico" é apenas uma palavra rebuscada para "que não contém ciclos".

Uma floresta é um grafo que não contém ciclos. Observe que isso significa que uma floresta conexa é uma árvore.

A definição acima concorda com sua intuição sobre quais grafos deveríamos chamar de árvores? Tente pensar em exemplos de árvores e certifique-se de que eles satisfazem a definição. Uma coisa a ter em mente é que, embora as árvores que estudamos em teoria dos grafos estejam relacionadas às árvores que você pode ver em outras áreas, a correspondência não é exata. Por exemplo, em antropologia, você pode estudar árvores genealógicas, como a de baixo,

Até aqui tudo bem, mas embora seus avós (provavelmente) não sejam parentes consanguíneos, se voltarmos o suficiente no tempo, é provável que eles tenham tido _algum_ ancestral comum. Se você traçar a árvore de você até esse ancestral comum e depois descer pelo seu outro avô, você teria um ciclo e, portanto, o grafo não seria uma árvore.

Você também pode ter visto algo chamado de _árvore de decisão_ (como o algoritmo para decidir se uma série converge ou diverge). Às vezes, essas também contêm ciclos, pois a decisão de um nó pode levar você de volta a um passo anterior.

Ambos os exemplos de árvores acima também têm outra característica que vale mencionar: há uma ordem clara para os vértices da árvore. Em geral, não há razão para que uma árvore tenha essa estrutura adicional, embora possamos impor tal estrutura considerando árvores enraizadas, nas quais simplesmente designamos um vértice como a _raiz_. Consideraremos tais árvores com mais detalhes adiante nesta seção.

###  Subseção Propriedades das árvores

Desejamos realmente entender as árvores. Isso significa que devemos descobrir propriedades das árvores; o que as torna especiais e o que há de especial nelas.

Uma árvore é um grafo conexo sem ciclos. Há mais alguma coisa que possamos dizer? Seria bom ter outras condições equivalentes para que um grafo seja uma árvore. Ou seja, gostaríamos de saber se existem propriedades da teoria dos grafos que todas as árvores possuem e, talvez, que _somente_ as árvores possuem.

Para ter uma noção dos tipos de coisas que podemos dizer, consideraremos três _proposições_ sobre árvores. Elas também ilustrarão técnicas de demonstração importantes que se aplicam a grafos em geral e que, por acaso, são um pouco mais fáceis para árvores.

Nossa primeira proposição fornece uma definição alternativa para árvore. Ou seja, ela fornece condições necessárias e suficientes para que um grafo seja uma árvore.

####  Proposição 4.2.1.

Um grafo \(T\) é uma árvore se, e somente se, entre cada par de vértices distintos de \(T\) existe um único caminho.

#### Demonstração.

Esta é uma afirmação "se, e somente se", então devemos provar duas implicações. Começamos provando que, se \(T\) é uma árvore, então entre cada par de vértices distintos existe um único caminho.

Suponha que \(T\) é uma árvore e sejam \(u\) e \(v\) vértices distintos (se \(T\) tem apenas um vértice, então a conclusão é satisfeita automaticamente). Devemos mostrar duas coisas para mostrar que existe um único caminho entre \(u\) e \(v\text{:}\) que existe um caminho e que não existe mais de um caminho. A primeira delas é automática, pois \(T\) é uma árvore, é conexa, então existe um caminho entre qualquer par de vértices.

Para mostrar que o caminho é único, supomos que existem dois caminhos entre \(u\) e \(v\text{,}\) e obtemos uma contradição. Os dois caminhos podem começar iguais, mas, como são diferentes, existe algum primeiro vértice \(u'\) após o qual os dois caminhos divergem. No entanto, como os dois caminhos terminam em \(v\text{,}\) existe algum primeiro vértice após \(u'\) que eles têm em comum, chame-o de \(v'\text{.}\) Agora considere os dois caminhos de \(u'\) a \(v'\text{.}\) Tomados em conjunto, eles formam um ciclo, o que contradiz nossa suposição de que \(T\) é uma árvore.

Agora consideramos a recíproca: se entre cada par de vértices distintos de \(T\) existe um único caminho, então \(T\) é uma árvore. Então suponha a hipótese: entre cada par de vértices distintos de \(T\) existe um único caminho. Para provar que \(T\) é uma árvore, devemos mostrar que ela é conexa e não contém ciclos.

A primeira metade disso é fácil: \(T\) é conexa, porque existe um caminho entre cada par de vértices. Para mostrar que \(T\) não tem ciclos, supomos que tem, para obter uma contradição. Sejam \(u\) e \(v\) dois vértices distintos em um ciclo de \(T\text{.}\) Como podemos ir de \(u\) a \(v\) percorrendo o ciclo no sentido horário ou anti-horário, existem dois caminhos de \(u\) a \(v\text{,}\) contradizendo nossa suposição.

Estabelecemos ambas as direções, então completamos a demonstração.

Leia a demonstração acima com muito cuidado. Observe que ambas as direções tinham duas partes: a existência de caminhos e a unicidade dos caminhos (que se relacionava ao fato de não haver ciclos). Neste caso, essas duas partes eram realmente separadas. De fato, se considerássemos apenas grafos sem ciclos (uma floresta), ainda poderíamos fazer as partes da demonstração que exploram a unicidade dos caminhos entre vértices, mesmo que possam não _existir_ caminhos entre vértices.

Essa observação nos permite enunciar o seguinte _corolário_ : 5

Um corolário é outro tipo de afirmação demonstrável, como uma proposição ou teorema, mas que decorre diretamente de outra afirmação já estabelecida, ou de sua demonstração.

####  Corolário 4.2.2.

Um grafo \(F\) é uma floresta se, e somente se, entre qualquer par de vértices em \(F\) existe no máximo um caminho.

Não apresentamos uma demonstração do corolário (afinal, espera-se que ele decorra diretamente da proposição), mas, para praticar, pede-se que você apresente uma demonstração cuidadosa nos exercícios. Ao fazê-lo, tente usar a demonstração por contrapositiva em vez da demonstração por contradição.

Nossa segunda proposição nos diz que todas as árvores têm folhas: vértices de grau um.

####  Proposição 4.2.3.

Qualquer árvore com pelo menos dois vértices tem pelo menos dois vértices de grau um.

#### Demonstração.

Damos uma demonstração por contradição. Seja \(T\) uma árvore com pelo menos dois vértices e suponha, ao contrário do estipulado, que não existem dois vértices de grau um.

Seja \(P\) um caminho em \(T\) de maior comprimento possível. Sejam \(u\) e \(v\) as extremidades do caminho. Como \(T\) não tem dois vértices de grau um, pelo menos um deles deve ter grau dois ou maior. Digamos que seja \(u\text{.}\) Sabemos que \(u\) é adjacente a um vértice no caminho \(P\text{,}\) mas agora ele também deve ser adjacente a outro vértice, chame-o de \(u'\text{.}\)

Onde está \(u'\text{?}\) Ele não pode ser um vértice de \(P\text{,}\) porque, se fosse, haveria dois caminhos distintos de \(u\) a \(u'\text{:}\) a aresta entre eles e a primeira parte de \(P\) (até \(u'\)). Mas \(u'\) também não pode estar fora de \(P\text{,}\) pois, se estivesse, haveria um caminho de \(u'\) a \(v\) mais longo que \(P\text{,}\) que tem o maior comprimento possível.

Essa contradição prova que deve haver pelo menos dois vértices de grau um. De fato, podemos dizer um pouco mais: \(u\) e \(v\) devem _ambos_ ter grau um.

A proposição é bastante útil ao provar afirmações sobre árvores, porque frequentemente provamos afirmações sobre árvores por _indução_. Para isso, precisamos reduzir uma árvore dada a uma árvore menor (para podermos aplicar a hipótese de indução). Livrar-nos de um vértice de grau um é uma escolha óbvia, e agora sabemos que sempre há um do qual nos livrar.

Para ilustrar como a indução é usada em árvores, consideraremos a relação entre o número de vértices e o número de arestas em árvores. Existe uma árvore com exatamente 7 vértices e 7 arestas? Tente desenhar uma. Uma árvore com 7 vértices poderia ter apenas 5 arestas? Há uma boa razão para que essas pareçam impossíveis de desenhar.

####  Proposição 4.2.4.

Seja \(T\) uma árvore com \(v\) vértices e \(e\) arestas. Então \(e = v-1\text{.}\)

#### Demonstração.

Daremos uma demonstração por indução sobre o número de vértices da árvore. Ou seja, provaremos que toda árvore com \(v\) vértices tem exatamente \(v-1\) arestas e, em seguida, usaremos indução para mostrar que isso é verdade para todo \(v \ge 1\text{.}\)

Para o caso base, considere todas as árvores com \(v = 1\) vértices. Existe apenas uma tal árvore: o grafo com um único vértice isolado. Esse grafo tem \(e = 0\) arestas, então vemos que \(e = v-1\) conforme necessário.

Agora, para o caso indutivo, fixe \(k \ge 1\) e suponha que todas as árvores com \(v=k\) vértices têm exatamente \(e=k-1\) arestas. Agora considere uma árvore arbitrária \(T\) com \(v = k+1\) vértices. Pela Proposição 4.2.3, \(T\) tem um vértice \(v_0\) de grau um. Seja \(T'\) a árvore resultante de remover \(v_0\) de \(T\) (junto com sua aresta incidente). Como removemos uma folha, \(T'\) ainda é uma árvore (os caminhos únicos entre pares de vértices em \(T'\) são os mesmos caminhos únicos entre eles em \(T\)).

Agora \(T'\) tem \(k\) vértices, então, pela hipótese de indução, tem \(k-1\) arestas. O que podemos dizer sobre \(T\text{?}\) Bem, ela tem uma aresta a mais que \(T'\text{,}\) então tem \(k\) arestas. Mas isso é exatamente o que queríamos: \(v=k+1\text{,}\) \(e=k\) então, de fato, \(e = v-1\text{.}\) Isso completa o caso indutivo e a demonstração.

Há uma característica muito importante dessa demonstração por indução que vale a pena observar. A indução faz sentido para demonstrações sobre grafos porque podemos pensar nos grafos como crescendo para grafos maiores. No entanto, isso NÃO funciona. Não seria correto começar com uma árvore com \(k\) vértices e, em seguida, adicionar um novo vértice e uma nova aresta para obter uma árvore com \(k+1\) vértices, e observar que o número de arestas também cresceu em um. Por que isso é ruim? Porque como você sabe que _toda_ árvore com \(k+1\) vértices é o resultado de adicionar um vértice à sua árvore inicial arbitrária? Você não sabe!

O ponto é que, sempre que você apresentar uma demonstração por indução de uma afirmação sobre grafos que vale para todos os grafos com \(v\) vértices, você deve começar com um grafo arbitrário com \(v+1\) vértices e, em seguida, _reduzir_ esse grafo a um grafo com \(v\) vértices, ao qual você pode aplicar sua hipótese de indução.

###  Subseção Árvores enraizadas

Até agora, pensamos nas árvores apenas como um tipo particular de grafo. No entanto, muitas vezes é útil adicionar estrutura adicional às árvores para ajudar a resolver problemas. Os dados frequentemente são estruturados como uma árvore. Este livro, por exemplo, tem uma estrutura de árvore: desenhe um vértice para o próprio livro. Em seguida, desenhe vértices para cada capítulo, conectados ao vértice do livro. Sob cada capítulo, desenhe um vértice para cada seção, conectando-o ao capítulo ao qual pertence. O grafo não terá nenhum ciclo; será uma árvore. Mas uma árvore com hierarquia clara, que não está presente se não identificarmos o vértice do livro como o "topo".

Assim que um vértice de uma árvore é designado como a raiz, todo outro vértice da árvore pode ser caracterizado por sua posição em relação à raiz. Isso funciona porque existe um único caminho entre quaisquer dois vértices em uma árvore. Então, a partir de qualquer vértice, podemos voltar à raiz de exatamente uma maneira. Isso também nos permite descrever como vértices distintos em uma árvore enraizada se relacionam.

Se dois vértices são adjacentes, então dizemos que um deles é o pai do outro, que é chamado de filho do pai. Dos dois, o pai é o vértice que está mais próximo da raiz. Assim, a raiz de uma árvore é um pai, mas não é filho de nenhum vértice (e é única nesse aspecto: todos os vértices que não são a raiz têm _exatamente um_ pai).

Não surpreendentemente, o filho de um filho de um vértice é chamado de neto do vértice (e ele é o avô). De modo mais geral, dizemos que um vértice \(v\) é um descendente de um vértice \(u\) desde que \(u\) seja um vértice no caminho de \(v\) até a raiz. Então chamaríamos \(u\) de ancestral de \(v\text{.}\)

Para a maioria das árvores (de fato, todas exceto os caminhos com uma extremidade sendo a raiz), haverá pares de vértices em que nenhum dos dois é descendente do outro. Poderíamos chamá-los de primos ou irmãos. De fato, os vértices \(u\) e \(v\) são chamados de irmãos desde que tenham o mesmo pai. Observe que irmãos nunca são adjacentes (você vê por quê?).

####  Exemplo 4.2.5.

Considere a árvore abaixo.

Se designarmos o vértice \(f\) como a raiz, então \(e\text{,}\) \(h\text{,}\) e \(i\) são os filhos de \(f\text{,}\) e são irmãos entre si. Entre as outras coisas que podemos dizer estão que \(a\) é filho de \(c\text{,}\) e um descendente de \(f\text{.}\) O vértice \(g\) é um descendente de \(f\text{,}\) de fato, é um neto de \(f\text{.}\) Os vértices \(g\) e \(d\) são irmãos, pois têm o pai comum \(e\text{.}\)

Observe como isso muda se escolhermos um vértice diferente para a raiz. Se \(a\) é a raiz, então seu único filho é \(c\text{,}\) que também tem apenas um filho, a saber, \(e\text{.}\) Teríamos então \(f\) como filho de \(e\) (em vez do contrário), e \(f\) é o descendente de \(a\text{,}\) em vez do ancestral. \(f\) e \(g\) agora são irmãos.

Toda essa linguagem floreada nos ajuda a descrever como _navegar_ por uma árvore. Percorrer uma árvore, visitando cada vértice em alguma ordem, é um passo fundamental em muitos algoritmos. Mesmo que a árvore não seja enraizada, podemos sempre formar uma árvore enraizada escolhendo qualquer vértice como a raiz. Aqui está um exemplo de por que fazer isso pode ser útil.

####  Exemplo 4.2.6.

Explique por que toda árvore é um grafo bipartido.

A chave de como particionamos a árvore no exemplo foi saber qual vértice atribuir a um conjunto em seguida. Escolhemos visitar todos os vértices da mesma geração antes de qualquer vértice da próxima geração. Isso geralmente é chamado de busca em largura (dizemos "busca" porque você frequentemente percorre uma árvore procurando vértices com certas propriedades).

Em contraste, também poderíamos ter particionado a árvore em uma ordem diferente. Comece pela raiz, coloque-a em \(A\text{.}\) Em seguida, procure um filho da raiz para colocar em \(B\text{.}\) Depois encontre um filho desse vértice, para \(A\text{,}\) e então encontre seu filho, para \(B\text{,}\) e assim por diante. Quando você chegar a um vértice sem filhos, volte ao seu pai e veja se o pai tem outros filhos. Assim, viajamos o mais longe possível da raiz o mais rápido possível e, em seguida, retrocedemos até podermos avançar novamente. Isso é chamado de busca em profundidade.

Essas explicações algorítmicas podem servir como uma demonstração de que toda árvore é bipartida, embora seja preciso ter cuidado para provar que os algoritmos estão _corretos_. Outra abordagem para provar que todas as árvores são bipartidas, usando indução, é solicitada nos exercícios.

###  Subseção Árvores geradoras

Uma das vantagens das árvores é que elas nos dão algumas maneiras simples de percorrer os vértices. Se um grafo conexo não é uma árvore, ainda podemos usar esses algoritmos de percurso se identificarmos um subgrafo que _é_ uma árvore.

Primeiro devemos considerar se isso faz sentido. Dado qualquer grafo conexo \(G\text{,}\) sempre haverá um subgrafo que é uma árvore? Bem, isso é, na verdade, fácil demais: você poderia simplesmente tomar um único vértice de \(G\text{.}\) Se quisermos usar esse subgrafo para nos dizer como visitar todos os vértices, então queremos que nosso subgrafo inclua todos os vértices. Chamamos tal árvore de árvore geradora. Acontece que todo grafo conexo tem uma (e geralmente muitas).

#### Árvore geradora.

Dado um grafo conexo \(G\text{,}\) uma árvore geradora de \(G\) é um subgrafo de \(G\) que é uma árvore e inclui todos os vértices de \(G\text{.}\)

Todo grafo conexo tem uma árvore geradora.

Como sabemos disso? Podemos dar um algoritmo para _encontrar_ uma árvore geradora! Comece com um grafo conexo \(G\text{.}\) Se não houver ciclo, então \(G\) já é uma árvore e terminamos. Se houver um ciclo, seja \(e\) qualquer aresta desse ciclo e considere o novo grafo \(G_1 = G - e\) (ou seja, o grafo que você obtém ao excluir \(e\)). Esse grafo ainda é conexo, pois \(e\) pertencia a um ciclo, havia pelo menos dois caminhos entre seus vértices incidentes. Agora repita: se \(G_1\) não tem ciclos, terminamos; caso contrário, defina \(G_2\) como \(G_1 - e_1\text{,}\) onde \(e_1\) é uma aresta em um ciclo de \(G_1\text{.}\) Continue. Esse processo deve eventualmente parar, pois há apenas um número finito de arestas a remover. O resultado será uma árvore e, como nunca removemos nenhum vértice, uma árvore _geradora_.

Esse não é, de forma alguma, o único algoritmo para encontrar uma árvore geradora. Você poderia ter começado com o grafo vazio e adicionado arestas que pertencem a \(G\) desde que adicioná-las não criasse um ciclo. Você tem algumas escolhas quanto a quais arestas adicionar primeiro: você poderia sempre adicionar uma aresta adjacente às arestas que já adicionou (após a primeira, é claro), ou adicioná-las usando alguma outra ordem. Qual árvore geradora você obtém depende dessas escolhas.

####  Exemplo 4.2.7.

Encontre duas árvores geradoras diferentes do grafo,

Embora não consideraremos isso em detalhes, esses algoritmos geralmente são aplicados a grafos _ponderados_. Aqui, cada aresta tem algum peso ou custo atribuído a ela. O objetivo é encontrar uma árvore geradora que tenha o menor peso combinado possível. Tal árvore é chamada de árvore geradora mínima. Encontrar a árvore geradora mínima usa basicamente os mesmos algoritmos que descrevemos acima, mas, ao escolher uma aresta para adicionar, você sempre escolhe a menor (ou, ao remover uma aresta, você sempre remove a maior). 6

Se você adiciona a menor aresta adjacente às arestas que já adicionou, você está fazendo o _algoritmo de Prim_. Se você adiciona a menor aresta de todo o grafo, você está seguindo o _algoritmo de Kruskal_.
