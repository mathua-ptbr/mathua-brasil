# Funtores essencialmente sobrejetores

A sobrejetividade essencial relaxa a sobrejetividade sobre os objetos para a sobrejetividade a menos de isomorfismo: todo objeto do contradomínio deve ser isomorfo a um objeto na imagem. Juntamente com a plenitude e fidelidade, ela caracteriza as equivalências de categorias. Esta aula define a sobrejetividade essencial, conta funtores essencialmente sobrejetores entre categorias discretas e grupoides e prova a caracterização das equivalências.

## Definição e notação

Um funtor $F:\mathcal{C}\to\mathcal{D}$ é **essencialmente sobrejetor** se, para todo objeto $d$ de $\mathcal{D}$, existe um objeto $c$ de $\mathcal{C}$ e um isomorfismo $F(c)\cong d$. A sobrejetividade essencial diz respeito às classes de isomorfismo dos objetos, e não aos próprios objetos.

## Sobrejetividade essencial a menos de isomorfismo

Para duas categorias discretas, os isomorfismos são apenas identidades, de modo que a sobrejetividade essencial é a sobrejetividade comum sobre os objetos. Um funtor da categoria discreta sobre $n$ objetos para a categoria discreta sobre $m$ objetos é essencialmente sobrejetor exatamente quando sua aplicação sobre os objetos é sobrejetora, e o número de tais funtores é o número de sobrejeções de um conjunto de $n$ elementos sobre um conjunto de $m$ elementos. Isso é $\sum_{i=0}^{m}(-1)^i\binom{m}{i}(m-i)^n$.

## Equivalências de categorias discretas

Um funtor é uma equivalência de categorias quando é pleno e fiel e essencialmente sobrejetor. Entre categorias discretas, pleno e fiel significa injetor sobre os objetos, e essencialmente sobrejetor significa sobrejetor sobre as classes de isomorfismo, que em uma categoria discreta são objetos isolados. Portanto, uma equivalência entre categorias discretas é exatamente uma bijeção sobre os objetos, de modo que ela existe apenas quando $n=m$ e, nesse caso, há $n!$ equivalências.

## Funtores essencialmente sobrejetores em grupoides

Seja $D$ uma união disjunta de $m$ grupoides conexos, cada um com $k$ objetos. Um funtor da categoria discreta sobre $n$ objetos para $D$ escolhe um objeto de $D$ para cada objeto da fonte. Ele é essencialmente sobrejetor exatamente quando sua função induzida sobre as $m$ componentes conexas é sobrejetora, pois objetos na mesma componente são isomorfos. A contagem é, portanto, o número de sobrejeções de $n$ objetos sobre $m$ componentes multiplicado por $k^n$ escolhas de um objeto dentro da componente escolhida para cada objeto da fonte.

## Teorema e esboço de prova

**Teorema.** Um funtor $F:\mathcal{C}\to\mathcal{D}$ é uma equivalência de categorias se, e somente se, é pleno e fiel e essencialmente sobrejetor.

- Prova. Esboço. Se $F$ é uma equivalência com quase-inverso $G$, os isomorfismos naturais $GF\cong 1_{\mathcal{C}}$ e $FG\cong 1_{\mathcal{D}}$ implicam que $F$ é pleno e fiel, pois a conjugação por isomorfismos naturais fornece bijeções sobre os conjuntos de morfismos. A sobrejetividade essencial decorre do fato de que todo $d$ é isomorfo a $F(G(d))$. Reciprocamente, se $F$ é pleno e fiel e essencialmente sobrejetor, escolha para cada $d$ um objeto $c_d$ e um isomorfismo $\varepsilon_d:F(c_d)\to d$. A plenitude e a fidelidade permitem definir $G$ sobre os objetos e os morfismos de modo que os isomorfismos escolhidos formem um isomorfismo natural $FG\cong 1_{\mathcal{D}}$, e o outro triângulo fornece $GF\cong 1_{\mathcal{C}}$.

## Exemplo resolvido

Para categorias discretas, o número de funtores essencialmente sobrejetores de uma categoria discreta de 4 elementos para uma categoria discreta de 2 elementos é $2^4-2=14$, pois há 16 funções e duas funções constantes falham na sobrejetividade. Há $4!=24$ equivalências de uma categoria discreta de 4 objetos para si mesma. Para um grupoide formado por 2 componentes conexas com 3 objetos cada, um funtor essencialmente sobrejetor de uma categoria discreta de 3 objetos tem $2^3-2=6$ aplicações sobrejetoras de componentes e $3^3=27$ escolhas de objeto dentro das componentes, resultando em 162 funtores.

## Contraexemplo e erro comum

Um funtor da categoria com um objeto e grupo de automorfismos trivial para uma categoria com dois objetos não isomorfos não pode ser essencialmente sobrejetor: sua imagem encontra apenas uma classe de isomorfismo e deixa a outra de fora. A sobrejetividade essencial exige que toda classe de isomorfismo do contradomínio esteja representada na imagem a menos de isomorfismo, de modo que deixar uma classe de fora viola a condição.

### Erro comum

Um erro comum é definir a sobrejetividade essencial como a sobrejetividade comum sobre os objetos. Em um grupoide com dois objetos isomorfos, um funtor de uma categoria com um objeto pode ser essencialmente sobrejetor sem ser sobrejetor sobre os objetos, pois o objeto de sua imagem é isomorfo ao objeto deixado de fora. A sobrejetividade sobre a tabela de objetos é forte demais na presença de isomorfismos não triviais.

## Conceitos relacionados

Esta aula se apoia em funtores covariantes e isomorfismos. Ela conduz à equivalência de categorias, esqueletos e equivalências adjuntas.
