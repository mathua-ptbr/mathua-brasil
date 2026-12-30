# Categorias de pré-feixes

A categoria de pré-feixes sobre uma categoria $\mathcal{C}$ é a categoria de funtores $[\mathcal{C}^{\mathrm{op}},\mathbf{Set}]$. É uma categoria completa e cocompleta com uma rica estrutura interna, e o mergulho de Yoneda identifica $\mathcal{C}$ dentro dela. Esta aula define a categoria de pré-feixes, conta seus objetos e morfismos em casos discretos finitos e estuda seus isomorfismos naturais.

## Definição e notação

A **categoria de pré-feixes** sobre uma categoria pequena $\mathcal{C}$ é a categoria de funtores $[\mathcal{C}^{\mathrm{op}},\mathbf{Set}]$ ou, mais geralmente, $[\mathcal{C}^{\mathrm{op}}, \mathcal{D}]$. Seus objetos são pré-feixes e seus morfismos são transformações naturais, compostas componente a componente. Às vezes é denotada por $\widehat{\mathcal{C}}$ quando o alvo é $\mathbf{Set}$.

## Objetos de uma categoria de pré-feixes

Se $\mathcal{C}$ é uma categoria discreta sobre $n$ objetos e o alvo é uma categoria discreta sobre $m$ objetos, então $\mathcal{C}^{\mathrm{op}}=\mathcal{C}$ e um pré-feixe é apenas um funtor da categoria discreta de $n$ objetos para a categoria discreta de $m$ objetos. Cada um dos $n$ objetos escolhe um dos $m$ objetos do alvo, de modo que a categoria de pré-feixes tem $m^n$ objetos.

## Morfismos de pré-feixes

Morfismos em uma categoria de pré-feixes são transformações naturais. Sobre uma fonte discreta com $n$ objetos, suponha que dois pré-feixes associem um conjunto de $a$ elementos e um conjunto de $b$ elementos a cada objeto. Um morfismo escolhe uma função de um conjunto de $a$ elementos para um conjunto de $b$ elementos em cada um dos $n$ objetos, com $b^a$ escolhas por objeto. Como a fonte é discreta, não há condições de naturalidade, de modo que o número de morfismos é $(b^a)^n=b^{an}$.

## Isomorfismos de pré-feixes

Isomorfismos em uma categoria de pré-feixes são isomorfismos naturais, que são transformações naturais com todas as componentes invertíveis. Sobre a categoria discreta com $n$ objetos, se dois pré-feixes associam um conjunto de $a$ elementos a cada objeto, cada isomorfismo de componente é uma bijeção com $a!$ escolhas e os $n$ objetos escolhem independentemente. Portanto, há $(a!)^n$ isomorfismos naturais entre os dois pré-feixes.

## Teorema e esboço de prova

**Teorema.** A categoria de pré-feixes $[\mathcal{C}^{\mathrm{op}},\mathbf{Set}]$ é uma categoria na qual limites e colimites são calculados ponto a ponto e seus isomorfismos são exatamente os isomorfismos naturais.

- Prova. Limites de pré-feixes podem ser formados avaliando em cada objeto e tomando o limite em $\mathbf{Set}$, com aplicações de restrição compatíveis herdadas da propriedade universal; a construção dual funciona para colimites. Isomorfismos em qualquer categoria de funtores são transformações naturais com componentes invertíveis, porque um inverso natural é equivalente a inversos componente a componente. Sobre uma categoria discreta, o limite ponto a ponto é simplesmente um produto e o colimite ponto a ponto é uma união disjunta, o que recupera as fórmulas de cardinalidade finita.

## Exemplo resolvido

Para uma categoria discreta sobre 2 objetos com alvo discreto sobre 3 objetos, a categoria de pré-feixes tem $3^2=9$ objetos. Sobre uma categoria discreta sobre 2 objetos com pré-feixes associando conjuntos de 2 elementos e alvo associando conjuntos de 3 elementos por objeto, há $(3^2)^2=3^4=81$ morfismos. Se ambos os pré-feixes associam conjuntos de 3 elementos a cada um dos 2 objetos, há $(3!)^2=36$ isomorfismos naturais.

## Contraexemplo e erro comum

Uma categoria de pré-feixes é geralmente muito maior que a categoria original. Para uma categoria com um único objeto correspondente a um grupo $G$ de ordem $n$, os pré-feixes em conjuntos são $G$-conjuntos; até mesmo a ação trivial de um elemento e a ação regular são objetos não isomorfos e há infinitos $G$-conjuntos finitos em geral. O mergulho de Yoneda captura apenas os pré-feixes representáveis.

### Erro comum

Um erro comum é pensar que limites e colimites em uma categoria de pré-feixes devem ser calculados usando o mergulho de Yoneda em vez de ponto a ponto. Embora o mergulho de Yoneda seja plenamente fiel e preserve limites, os colimites de pré-feixes são calculados ponto a ponto e não precisam vir de colimites na categoria original sem feixificação ou outra localização.

## Conceitos relacionados

Esta aula se baseia em pré-feixes e categorias de funtores. Ela conduz à teoria dos topos, feixes, ao mergulho de Yoneda e às construções universais em categorias de funtores.
