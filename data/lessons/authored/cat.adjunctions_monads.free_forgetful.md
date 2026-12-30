# Adjunções livres-esquecidas

Construções livres são adjuntas à esquerda de funtores esquecidos, e a adjunção diz que uma aplicação saindo de um objeto livre é o mesmo que uma escolha de imagens para seus geradores. O funtor espaço vetorial livre de conjuntos para espaços vetoriais sobre um corpo finito fornece um exemplo completamente finito com cardinalidades explícitas. Esta aula define adjunções livres-esquecidas, conta aplicações lineares saindo de espaços vetoriais livres e verifica a bijeção da adjunção em conjuntos finitos.

## Definição e notação

Seja $F:S\mapsto F(S)$ o funtor que envia um conjunto $S$ ao espaço vetorial com base $S$ sobre um corpo $k$, e seja $U$ o funtor esquecido de espaços vetoriais para conjuntos. A **adjunção livre-esquecida** $F\dashv U$ é testemunhada pela bijeção natural $$\operatorname{Hom}_{\mathrm{Vect}}(F(S),V)\cong\operatorname{Hom}_{\mathbf{Set}}(S,U(V)),$$ que envia uma aplicação linear à sua restrição aos elementos da base e uma função à sua única extensão linear.

## Espaços vetoriais livres e funtor esquecido

Se o corpo tem $q$ elementos e $S$ tem $n$ elementos, o espaço vetorial livre $F(S)$ tem dimensão $n$ sobre $k$, logo tem $q^n$ elementos. Por exemplo, sobre $\mathbb{F}_2$ em um conjunto de 3 elementos, o espaço vetorial livre tem $2^3=8$ elementos, incluindo o vetor nulo. A unidade da adjunção é a inclusão $S\to U(F(S))$ que envia cada elemento a si mesmo como vetor da base.

## Aplicações lineares a partir de um espaço vetorial livre

Uma aplicação linear de $F(S)$ para um espaço vetorial $V$ é determinada por seus valores na base $S$ e, reciprocamente, qualquer atribuição $S\to V$ se estende de modo único a uma aplicação linear. Se $\dim V=m$ sobre $\mathbb{F}_q$, então $|V|=q^m$, de modo que há $(q^m)^n=q^{mn}$ aplicações lineares $F(S)\to V$. A bijeção da adjunção converte essa contagem no número de funções arbitrárias do conjunto $S$ de $n$ elementos para o conjunto subjacente de $V$ com $q^m$ elementos, que também é $(q^m)^n$.

## Elementos não nulos e a unidade

A imagem da unidade $\eta_S:S\to F(S)$ consiste nos $n$ vetores da base, que são não nulos. Todo o espaço vetorial livre tem $q^n$ elementos, logo tem $q^n-1$ elementos não nulos. Os elementos não nulos adicionais fora da imagem da unidade são combinações lineares dos vetores da base. Sobre $\mathbb{F}_2$ em um conjunto de 2 elementos, o espaço livre tem 4 elementos e 3 elementos não nulos, enquanto a imagem da unidade tem apenas os 2 vetores da base.

## Teorema e esboço de prova

**Teorema.** O funtor espaço vetorial livre $F$ é adjunto à esquerda do funtor esquecido $U$, e a unidade $\eta_S:S\to U(F(S))$ é a inclusão canônica de uma base.

- Prova. Para qualquer conjunto finito $S$ e espaço vetorial $V$, associe a uma transformação linear $T:F(S)\to V$ a sua restrição $T\circ\eta_S\in\operatorname{Hom}_{\mathbf{Set}}(S,U(V))$. Dada uma função $f:S\to U(V)$, existe uma única extensão linear $\widetilde{f}:F(S)\to V$ definida em combinações lineares finitas por $\widetilde{f}(\sum c_s s)=\sum c_s f(s)$. A unicidade decorre do fato de que os elementos da base geram $F(S)$ e a linearidade torna $\widetilde{f}$ bem definida. As duas construções são inversas, provando a bijeção; a naturalidade em $S$ e $V$ é imediata das definições de pré-composição e pós-composição.

## Exemplo resolvido

Sobre $\mathbb{F}_3$, seja $S$ com 2 elementos e seja $V$ com dimensão 2. Então $|V|=3^2=9$ e há $9^2=81$ aplicações lineares do espaço vetorial livre de dimensão 2 para $V$. O espaço vetorial livre sobre $S$ tem $3^2=9$ elementos e 8 elementos não nulos. A imagem da unidade contém os 2 vetores da base.

## Contraexemplo e erro comum

Um funtor esquecido não precisa ter adjunto à esquerda em toda categoria. Por exemplo, o funtor esquecido de corpos para conjuntos não tem adjunto à esquerda porque não existe corpo livre sobre um conjunto arbitrário de geradores: a soma de dois geradores em um corpo precisa ser invertível, e os axiomas de corpo envolvem inversos para todos os elementos não nulos, o que não pode ser gerado livremente sem equações que destroem a liberdade.

### Erro comum

Um erro comum é contar aplicações lineares saindo de um espaço vetorial livre por funções arbitrárias sobre o espaço vetorial, em vez de sobre a base. Uma aplicação linear é determinada por seus valores em uma base, dando $|V|^n$ aplicações; funções arbitrárias sobre todo o espaço de $q^n$ elementos totalizariam $|V|^{q^n}$, que é muito maior. A adjunção usa o conjunto gerador $S$, não todo o espaço vetorial livre.

## Conceitos relacionados

Esta aula se apoia em funtores adjuntos e categorias concretas. Ela conduz a grupos livres, módulos livres, álgebras livres, mônadas provenientes de adjunções e álgebra universal.
