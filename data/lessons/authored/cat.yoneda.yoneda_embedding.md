# O mergulho de Yoneda

Toda categoria se mergulha plenamente fiel em sua categoria de pré-feixes por meio do mergulho de Yoneda, que envia um objeto ao seu pré-feixe representável. Esse mergulho transforma objetos abstratos em funtores concretos com valores em conjuntos e é a versão categórica da representação de Cayley. Esta lição define o mergulho, calcula sua ação sobre hom-conjuntos e conta os pré-feixes representáveis a menos de isomorfismo natural.

## Definição e notação

O **mergulho de Yoneda** $y:\mathcal{C}\to[\mathcal{C}^{\mathrm{op}},\mathbf{Set}]$ envia um objeto $A$ ao pré-feixe $y(A)=\operatorname{Hom}_{\mathcal{C}}(-,A)$ e um morfismo $f:A\to B$ à transformação natural $y(A)\Rightarrow y(B)$ dada pela pós-composição com $f$. A categoria de pré-feixes $[\mathcal{C}^{\mathrm{op}},\mathbf{Set}]$ também é chamada de categoria de pré-feixes sobre $\mathcal{C}$.

## O mergulho de Yoneda e os pré-feixes representáveis

A categoria de elementos de $y(A)=\operatorname{Hom}(-,A)$ é a categoria de fatias sobre $A$: seus objetos são os morfismos $x\to A$. Em uma categoria finita com $n$ objetos, $k$ endomorfismos em cada objeto e $m$ morfismos de cada outro objeto em $A$, essa fatia tem $k+(n-1)m$ objetos. Isso identifica os dados concretos de um pré-feixe representável como os elementos generalizados de $A$.

## Mergulho plenamente fiel e transformações naturais

O mergulho de Yoneda é plenamente fiel: as transformações naturais $y(A)\Rightarrow y(B)$ estão em bijeção com os morfismos $A\to B$. Na categoria dos conjuntos finitos, um morfismo $A\to B$ é uma função e o número de transformações naturais entre os pré-feixes representáveis é $b^a$, onde $|A|=a$ e $|B|=b$. A direção se inverte duas vezes porque o funtor hom é contravariante em sua primeira variável e a transformação natural é covariante no morfismo.

## Pré-feixes representáveis a menos de isomorfismo

Os pré-feixes representáveis $y(A)$ e $y(B)$ são naturalmente isomorfos exatamente quando $A$ e $B$ são isomorfos. Portanto, o número de pré-feixes representáveis a menos de isomorfismo natural é igual ao número de classes de isomorfismo de objetos da categoria. Se uma categoria finita tem $n$ objetos particionados em classes de isomorfismo de tamanho $k$ cada, há $n/k$ pré-feixes representáveis a menos de isomorfismo, um para cada classe.

## Teorema e esboço de prova

**Teorema.** O mergulho de Yoneda $y:\mathcal{C}\to[\mathcal{C}^{\mathrm{op}},\mathbf{Set}]$ é plenamente fiel e um objeto $A$ é determinado de forma única a menos de isomorfismo pelo pré-feixe representável $y(A)$.

- Prova. A plena fidelidade é o lema de Yoneda aplicado ao pré-feixe $\operatorname{Hom}(-,B)$: as transformações naturais $\operatorname{Hom}(-,A)\Rightarrow\operatorname{Hom}(-,B)$ correspondem bijetivamente a elementos de $\operatorname{Hom}(A,B)$ ao se avaliar em $1_A$, e a naturalidade recupera a transformação a partir do morfismo. A fidelidade segue porque dois morfismos que dão a mesma transformação natural coincidem em $1_A$, e a plenitude porque todo morfismo $A\to B$ dá uma transformação natural por pós-composição. Se $y(A)\cong y(B)$, a plena fidelidade transforma o isomorfismo natural em um par de morfismos $A\to B$ e $B\to A$ cujas composições correspondem a transformações naturais identidade, logo são identidades, de modo que $A\cong B$.

## Exemplo resolvido

Suponha que uma categoria finita tenha 6 objetos em classes de isomorfismo de tamanho 2 cada, de modo que ela tem 3 pré-feixes representáveis a menos de isomorfismo. Se a categoria tem 4 objetos, 2 endomorfismos em cada objeto e 3 morfismos de cada outro objeto em um objeto fixado $A$, a categoria de elementos de $y(A)$ tem $2+3\cdot3=11$ objetos. Na categoria de pré-feixes sobre conjuntos finitos, o número de transformações naturais $y(A)\Rightarrow y(B)$ é $5^3=125$ quando $|A|=3$ e $|B|=5$.

## Contraexemplo e erro comum

O mergulho de Yoneda não é essencialmente sobrejetor em geral. Sobre conjuntos finitos, seja $F(X)$ o conjunto dos subconjuntos de $X$ de cardinalidade no máximo um; o pullback torna $F$ um pré-feixe. Se $F$ fosse representável por um conjunto finito $A$, então $|F(X)|=|X|^{|A|}$ para todo $X$ finito. Em um conjunto unitário $X$, $F(X)$ tem dois elementos, o conjunto vazio e o conjunto unitário, enquanto $|X|^{|A|}=1$ para todo $A$. Assim, $F$ não é representável.

### Erro comum

Um erro comum é pensar que o mergulho de Yoneda é um isomorfismo de categorias. Ele é plenamente fiel, mas sua imagem essencial consiste apenas nos pré-feixes representáveis, uma subclasse pequena de todos os pré-feixes. Sobre conjuntos finitos, o pré-feixe dos subconjuntos de cardinalidade no máximo um não é representável, de modo que o mergulho de Yoneda não é essencialmente sobrejetor e, portanto, não é um isomorfismo de categorias.

## Conceitos relacionados

Esta lição se apoia no lema de Yoneda e nos pré-feixes. Ela conduz às categorias de pré-feixes, ao mergulho de Cayley de grupos via Yoneda, ao completamento de Dedekind-MacNeille e à densidade dos representáveis entre os pré-feixes.
