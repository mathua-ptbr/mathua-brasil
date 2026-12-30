# Módulos


## Definição

Um módulo é a estrutura algébrica obtida ao substituir o corpo de escalares, na definição de um espaço vetorial, por um anel. A motivação é que várias construções familiares, como os ideais dentro de um anel, os grupos abelianos considerados com sua ação canônica de \(\mathbb{Z}\) e os anéis de polinômios vistos sobre seu anel de coeficientes, encaixam-se em um único padrão no qual os escalares não precisam ser invertíveis. A teoria resultante é mais ampla do que a dos espaços vetoriais e fornece a linguagem comum usada em toda a álgebra comutativa e a álgebra homológica.

Seja \(R\) um anel com unidade. Um módulo à esquerda sobre \(R\), ou simplesmente um \(R\)-módulo à esquerda, é um grupo abeliano \((M, +)\) equipado com uma multiplicação por escalar \(\cdot : R \times M \to M\) que satisfaz os seguintes axiomas:

- Distributividade em relação à adição do módulo: para todos \(r \in R\) e \(\mathbf{u}, \mathbf{v} \in M\), tem-se \(r \cdot (\mathbf{u} + \mathbf{v}) = r \cdot \mathbf{u} + r \cdot \mathbf{v}\). 
- Distributividade em relação à adição do anel: para todos \(r, s \in R\) e \(\mathbf{v} \in M\), tem-se \((r + s) \cdot \mathbf{v} = r \cdot \mathbf{v} + s \cdot \mathbf{v}\).
- Compatibilidade com a multiplicação do anel: para todos \(r, s \in R\) e \(\mathbf{v} \in M\), tem-se \((rs) \cdot \mathbf{v} = r \cdot (s \cdot \mathbf{v})\).
- Ação da identidade: para todo \(\mathbf{v} \in M\), a identidade multiplicativa \(1 \in R\) satisfaz \(1 \cdot \mathbf{v} = \mathbf{v}\).

Um módulo à direita sobre \(R\) é definido de forma análoga, colocando o escalar à direita do vetor e invertendo a condição de compatibilidade para \(\mathbf{v} \cdot (rs) = (\mathbf{v} \cdot r) \cdot s\). Quando \(R\) é comutativo, as duas noções coincidem, e fala-se simplesmente de um \(R\)-módulo.

> O anel \(R\) sobre o qual \(M\) é definido é chamado de anel de escalares de \(M\). Quando \(R\) é um corpo, os axiomas reduzem-se exatamente aos de um espaço vetorial, de modo que todo espaço vetorial é um módulo e a teoria dos módulos contém a teoria dos espaços vetoriais como caso particular.


## Propriedades

Várias consequências elementares decorrem diretamente dos axiomas. Para qualquer \(\mathbf{v} \in M\), a multiplicação pela identidade aditiva do anel satisfaz \(0 \cdot \mathbf{v} = \mathbf{0}\). Para ver isso, escreve-se:

\[  
0 \cdot \mathbf{v} = (0 + 0) \cdot \mathbf{v} = 0 \cdot \mathbf{v} + 0 \cdot \mathbf{v}  
\]

e então cancela-se \(0 \cdot \mathbf{v}\) de ambos os lados usando a estrutura de grupo abeliano de \((M, +)\). Um argumento análogo mostra que \(r \cdot \mathbf{0} = \mathbf{0}\) para todo \(r \in R\), e que \((-r) \cdot \mathbf{v} = -(r \cdot \mathbf{v}) = r \cdot (-\mathbf{v})\) para todos \(r \in R\) e \(\mathbf{v} \in M\). Em particular, tomando \(r = 1\) obtém-se \((-1) \cdot \mathbf{v} = -\mathbf{v}\).

Uma diferença em relação aos espaços vetoriais diz respeito à possível presença de elementos não nulos que são anulados por algum escalar não nulo. Um elemento \(\mathbf{v} \in M\) é chamado de elemento de torção se existe um \(r \in R\) não nulo tal que \(r \cdot \mathbf{v} = \mathbf{0}\). O conjunto de todos os elementos de torção de \(M\) é denotado por \(T(M)\) e, quando \(R\) é um domínio de integridade, é um submódulo de \(M\). Um módulo é chamado de livre de torção se \(T(M) = \{\mathbf{0}\}\), e de módulo de torção se \(T(M) = M\). A ausência de torção é precisamente a propriedade que os espaços vetoriais desfrutam automaticamente, pois em um corpo a equação \(\alpha \cdot \mathbf{v} = \mathbf{0}\) com \(\alpha \neq 0\) força \(\mathbf{v} = \mathbf{0}\) pela invertibilidade de \(\alpha\).


## Hierarquia algébrica

As estruturas introduzidas até aqui formam uma cadeia de rigidez crescente. Um grupo carrega uma operação com inversos. Um anel carrega duas operações, com inversos garantidos apenas para a adição. Um corpo carrega duas operações, com inversos garantidos tanto para a adição quanto para todos os elementos não nulos sob multiplicação. Um espaço vetorial é então construído sobre um corpo, com o corpo agindo sobre um conjunto separado de vetores por escalonamento.

Um módulo situa-se entre os anéis e os espaços vetoriais nesse quadro. Ele é construído da mesma forma que um espaço vetorial, mas o corpo de escalares é substituído por um anel. A perda dos inversos multiplicativos para escalares gerais produz uma teoria significativamente mais rica em patologias:

- Bases podem não existir.
- O posto, quando definido, pode não ser invariante para anéis arbitrários.
- Fenômenos de torção aparecem e desempenham um papel estrutural.

> Todo espaço vetorial é um módulo sobre seu corpo de escalares, e todo grupo abeliano é um módulo sobre o anel dos inteiros. A categoria dos módulos sobre um anel \(R\) generaliza tanto os espaços vetoriais quanto os grupos abelianos, e reduz-se a qualquer um deles no caso particular apropriado.


## Exemplos

O exemplo mais fundamental é o seguinte. Todo grupo abeliano \((A, +)\) carrega uma única estrutura de \(\mathbb{Z}\)-módulo, na qual a multiplicação por escalar de um inteiro \(n\) por um elemento \(a \in A\) é definida por adição repetida. Para \(n > 0\) define-se:

\[  
n \cdot a = \underbrace{a + a + \cdots + a}_{n \text{ parcelas}}  
\]

Para \(n < 0\) define-se \(n \cdot a = -((-n) \cdot a)\), e para \(n = 0\) define-se \(0 \cdot a = 0\). Os quatro axiomas de módulo reduzem-se, nesse caso, a propriedades padrão dos múltiplos inteiros em um grupo abeliano, de modo que a teoria dos \(\mathbb{Z}\)-módulos e a teoria dos grupos abelianos coincidem.

Seja \(R\) um anel e seja \(n\) um inteiro positivo. O conjunto \(R^n\) das \(n\)-uplas ordenadas com entradas em \(R\), equipado com adição componente a componente e multiplicação por escalar componente a componente, é um \(R\)-módulo. Esta é a generalização direta do espaço vetorial \(F^n\) considerado sobre um corpo \(F\). Quando \(R = \mathbb{Z}\), o módulo \(\mathbb{Z}^n\) é o exemplo prototípico de módulo livre de posto finito.


Todo anel \(R\) é um módulo sobre si mesmo, com multiplicação por escalar dada pela multiplicação do anel. Os submódulos de \(R\) considerados como \(R\)-módulo à esquerda são precisamente os ideais à esquerda de \(R\). Essa perspectiva unifica a linguagem dos ideais e dos módulos e fornece uma das principais motivações para o estudo de módulos em álgebra comutativa.

O conjunto \(\mathbb{Z}/n\mathbb{Z}\) é um grupo abeliano de ordem \(n\), de modo que, pela construção acima, é um \(\mathbb{Z}\)-módulo. Todo elemento \(\bar{a} \in \mathbb{Z}/n\mathbb{Z}\) satisfaz \(n \cdot \bar{a} = 0\), então o módulo inteiro é de torção. Isso mostra que mesmo um \(\mathbb{Z}\)-módulo finitamente gerado pode não admitir uma base, pois a existência de um elemento de torção impede que qualquer subconjunto que o contenha seja linearmente independente.


## Submódulos

Um subconjunto não vazio \(N \subseteq M\) é chamado de submódulo de \(M\) se \(N\) é ele próprio um \(R\)-módulo sob as operações herdadas de \(M\). Equivalentemente, \(N\) é um submódulo se, para todos \(\mathbf{u}, \mathbf{v} \in N\) e todo \(r \in R\), tem-se \(\mathbf{u} + \mathbf{v} \in N\) e \(r \cdot \mathbf{v} \in N\). As duas condições juntas expressam o fechamento sob combinações \(R\)-lineares arbitrárias, e implicam que o elemento nulo \(\mathbf{0}\) pertence a todo submódulo.

Todo módulo \(M\) tem pelo menos dois submódulos: o submódulo trivial \(\{\mathbf{0}\}\) e o próprio \(M\). Qualquer submódulo diferente de \(M\) é chamado de submódulo próprio.

Como exemplo, considere o \(\mathbb{Z}\)-módulo \(\mathbb{Z}\) e o subconjunto \(2\mathbb{Z}\) dos inteiros pares. Para quaisquer \(a, b \in 2\mathbb{Z}\) a soma \(a + b\) é novamente par, e para quaisquer \(n \in \mathbb{Z}\) e \(a \in 2\mathbb{Z}\) o produto \(n \cdot a\) também é par. Ambas as condições de fechamento são satisfeitas, então \(2\mathbb{Z}\) é um submódulo de \(\mathbb{Z}\). Mais geralmente, todo subgrupo de um grupo abeliano \(A\) é automaticamente um \(\mathbb{Z}\)-submódulo de \(A\), pois a estrutura aditiva já controla a multiplicação por escalar inteiro.


## Módulos livres e bases

Um subconjunto \(S \subseteq M\) é chamado de linearmente independente sobre \(R\) se a única combinação finita

\[  
r_1 \mathbf{v}_1 + r_2 \mathbf{v}_2 + \cdots + r_k \mathbf{v}_k = \mathbf{0}  
\]

com \(\mathbf{v}_i \in S\) e \(r_i \in R\) é a trivial, na qual todo coeficiente \(r_i\) é igual a zero. Diz-se que o conjunto \(S\) gera \(M\) se todo elemento de \(M\) pode ser escrito como uma combinação \(R\)-linear finita de elementos de \(S\). Uma base de \(M\) é um conjunto gerador linearmente independente.

Um módulo que admite uma base é chamado de módulo livre, e a cardinalidade de qualquer base é chamada de seu posto. Para módulos sobre um anel comutativo o posto é bem definido, no sentido de que quaisquer duas bases têm a mesma cardinalidade. O módulo \(R^n\) é livre de posto \(n\) sobre \(R\), com base dada pelas \(n\)-uplas canônicas que têm um 1 em uma posição e 0 em todas as outras.

Nem todo módulo é livre. O \(\mathbb{Z}\)-módulo \(\mathbb{Z}/n\mathbb{Z}\) não admite base sempre que \(n > 1\), pois todo elemento é anulado por \(n\) e não pode pertencer a um conjunto linearmente independente. Este é o ponto preciso em que a analogia com os espaços vetoriais se rompe. Sobre um corpo todo módulo é livre, e o posto coincide com a dimensão. Sobre um anel geral, a liberdade é a exceção e não a regra.

> Os inteiros \(\mathbb{Z}\), considerados como um \(\mathbb{Z}\)-módulo, são livres de posto 1 com base \(\{1\}\). O módulo \(\mathbb{Z}/2\mathbb{Z}\), em contraste, é gerado pelo único elemento \(\bar{1}\), mas \(\bar{1}\) não é linearmente independente porque \(2 \cdot \bar{1} = 0\) vale em \(\mathbb{Z}/2\mathbb{Z}\) enquanto \(2 \neq 0\) em \(\mathbb{Z}\).


## Homomorfismos e isomorfismos de módulos

Um homomorfismo de módulos, também chamado de aplicação \(R\)-linear, é uma função \(\varphi : M \to N\) entre dois \(R\)-módulos à esquerda que preserva tanto a estrutura aditiva quanto a ação do anel. Explicitamente, \(\varphi\) é um homomorfismo se, para todos \(\mathbf{u}, \mathbf{v} \in M\) e todo \(r \in R\), valem as duas identidades a seguir:

\[\varphi(\mathbf{u} + \mathbf{v}) = \varphi(\mathbf{u}) + \varphi(\mathbf{v})\]  
\[\varphi(r \cdot \mathbf{v}) = r \cdot \varphi(\mathbf{v})\]

Essas duas condições podem ser combinadas no único requisito de que \(\varphi(r\mathbf{u} + s\mathbf{v}) = r \varphi(\mathbf{u}) + s \varphi(\mathbf{v})\) para todos \(r, s \in R\) e \(\mathbf{u}, \mathbf{v} \in M\). O núcleo e a imagem de um homomorfismo de módulos são definidos como segue:

\[\ker(\varphi) = \{\mathbf{v} \in M : \varphi(\mathbf{v}) = \mathbf{0}\}\]  
\[\mathrm{im}(\varphi) = \{\varphi(\mathbf{v}) : \mathbf{v} \in M\}\]

O núcleo é um submódulo de \(M\), e a imagem é um submódulo de \(N\). Um homomorfismo é injetor se e somente se seu núcleo se reduz ao submódulo nulo.

Um homomorfismo de módulos que é bijetor é chamado de isomorfismo de módulos, e dois módulos são isomorfos, escrito \(M \cong N\), se existe um isomorfismo entre eles. Como ilustração de quão flexível a noção pode ser, considere o \(\mathbb{Z}\)-módulo \(\mathbb{Z}\) e a aplicação \(\varphi : \mathbb{Z} \to \mathbb{Z}\) definida por \(\varphi(a) = 2a\). Para quaisquer \(a, b \in \mathbb{Z}\) tem-se:

\[  
\begin{align}  
\varphi(a + b) &= 2(a + b) \\\\[6pt]  
&= 2a + 2b \\\\[6pt]  
&= \varphi(a) + \varphi(b)  
\end{align}  
\]

Uma verificação direta também mostra \(\varphi(n \cdot a) = 2na = n \cdot \varphi(a)\) para todo \(n \in \mathbb{Z}\), então \(\varphi\) é \(\mathbb{Z}\)-linear. Seu núcleo é o submódulo trivial \(\{0\}\), então \(\varphi\) é injetora, e sua imagem é o submódulo próprio \(2\mathbb{Z}\). A aplicação \(\varphi\) é, portanto, um isomorfismo entre \(\mathbb{Z}\) e seu submódulo próprio \(2\mathbb{Z}\), um fenômeno que não pode ocorrer para espaços vetoriais de dimensão finita, nos quais uma aplicação linear injetora de um espaço nele mesmo é necessariamente sobrejetora.

> O exemplo acima destaca uma das diferenças mais importantes entre módulos e espaços vetoriais. O teorema do posto e da nulidade e a equivalência entre injetividade e sobrejetividade para endomorfismos de espaços de dimensão finita dependem ambos da ausência de torção e da liberdade de todo espaço vetorial, propriedades que falham no contexto geral da teoria dos módulos.
