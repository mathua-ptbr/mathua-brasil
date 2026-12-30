# Funtores Hom

Para um objeto fixo em uma categoria, os morfismos que saem dele formam um funtor covariante para conjuntos, enquanto os morfismos que entram nele formam um funtor contravariante para conjuntos. Esses funtores hom são as sondagens básicas da teoria das categorias e os objetos do mergulho de Yoneda. Esta aula define ambos os funtores hom, descreve sua ação sobre morfismos e calcula o tamanho dos funtores hom em categorias finitas e cadeias.

## Definição e notação

Seja $\mathcal{C}$ uma categoria localmente pequena e $c$ um objeto. O **funtor hom covariante** $\operatorname{Hom}(c,-):\mathcal{C}\to\mathbf{Set}$ leva um objeto $x$ em $\operatorname{Hom}(c,x)$ e um morfismo $f:x\to y$ na função $f\circ(-):\operatorname{Hom}(c,x)\to\operatorname{Hom}(c,y)$. O **funtor hom contravariante** $\operatorname{Hom}(-,c):\mathcal{C}^{\mathrm{op}}\to\mathbf{Set}$ leva $x$ em $\operatorname{Hom}(x,c)$ e um morfismo $f:x\to y$ na pré-composição $(-)\circ f:\operatorname{Hom}(y,c)\to\operatorname{Hom}(x,c)$.

## Funtores hom covariante e contravariante

Ambos os funtores hom são funtores porque a composição é associativa e as identidades agem trivialmente. Para uma categoria finita com $n$ objetos, $k$ endomorfismos em cada objeto e $m$ morfismos entrando em um objeto fixo $c$ a partir de cada outro objeto, o funtor hom covariante em $c$ reúne $k$ endomorfismos de $c$ e $m$ morfismos para cada um dos $n-1$ outros objetos. O número total de elementos em todos os objetos é, portanto, $k+(n-1)m$. O funtor hom contravariante em $c$ tem o mesmo total quando $m$ conta os morfismos entrando em $c$ a partir de cada outro objeto.

## Ação do funtor hom sobre morfismos

Sobre morfismos, o funtor hom covariante leva $f:x\to y$ na aplicação $f_*:g\mapsto f\circ g$. O funtor hom contravariante leva $f:x\to y$ em $f^*:h\mapsto h\circ f$ na direção oposta. A funtorialidade se resume às identidades $(g\circ f)_*=g_*\circ f_*$ e $(g\circ f)^*=f^*\circ g^*$. Em uma categoria finita, essas aplicações agem entre conjuntos finitos de morfismos, e sua injetividade ou sobrejetividade codifica se $f$ é um monomorfismo ou um epimorfismo.

## Funtores hom em categorias finas

Na categoria fina de uma cadeia com $n$ objetos numerados $1<\dots<n$, o hom-conjunto $\operatorname{Hom}(c,y)$ é um singleton quando $c\le y$ e vazio caso contrário. Para o $i$-ésimo objeto $c$, o funtor hom covariante é não vazio exatamente nos objetos numerados $i,i+1,\dots,n$, de modo que, em todos os objetos, ele tem $n-i+1$ elementos. Esse padrão simples de suporte faz das categorias finas um laboratório limpo para cálculos de funtores hom.

## Proposição e esboço de prova

**Proposição.** O funtor hom covariante preserva a ordem de composição e as identidades, e para todo morfismo $f:x\to y$ a aplicação induzida $f_*$ é injetiva exatamente quando $f$ é um monomorfismo.

- Prova. Se $f:x\to y$ e $g:y\to z$, então para $h:c\to x$ temos $(g\circ f)_*(h)=(g\circ f)\circ h=g\circ(f\circ h)=g_*(f_*(h))$, usando a associatividade. Além disso, $(1_x)_*(h)=1_x\circ h=h$. Para a segunda afirmação, $f_*$ é injetiva quando $f\circ g_1=f\circ g_2$ para $g_1,g_2:c\to x$ paralelos implica $g_1=g_2$, que é a definição de cancelamento de um monomorfismo para todos os objetos de teste $c$. Reciprocamente, se $f_*$ é injetiva para todo $c$, tomando $c$ arbitrário obtém-se o cancelamento à esquerda, logo $f$ é um monomorfismo.

## Exemplo resolvido

Em uma categoria finita com 4 objetos, 2 endomorfismos em cada objeto e 3 morfismos de um objeto fixo $c$ para cada outro objeto, o funtor hom covariante em $c$ tem $2+3\cdot3=11$ elementos em todos os objetos. Para o funtor hom contravariante entrando em um $c$ fixo com os mesmos dados, a contagem também é $2+3\cdot3=11$. Na categoria de cadeia com 6 objetos, o funtor hom covariante no 2º objeto tem $6-2+1=5$ elementos em todos os objetos.

## Contraexemplo e erro comum

Funtores representáveis não precisam ter valores finitos em geral. Por exemplo, $\operatorname{Hom}_{\mathbf{Set}}(\{*\},-)$ é naturalmente isomorfo ao funtor identidade em conjuntos e assume valores infinitos em conjuntos infinitos, de modo que as contagens finitas acima se aplicam apenas às categorias finitas indicadas. Mesmo em uma categoria finita, o funtor hom pode ter valores vazios, como acontece quando $c$ não está abaixo de um dado objeto em uma categoria fina.

### Erro comum

Um erro comum é definir $\operatorname{Hom}(c,-)$ com o contradomínio fixo em vez do domínio. O funtor hom covariante fixa o domínio $c$ e varia o contradomínio; o funtor hom contravariante fixa o contradomínio $c$ e varia o domínio. Trocá-los inverte a direção das aplicações induzidas sobre os morfismos.

## Conceitos relacionados

Esta aula se baseia em funtores covariantes e contravariantes. Ela conduz aos funtores representáveis, ao lema de Yoneda, ao mergulho de Yoneda e à definição de adjunção por meio de bijeções de hom-conjuntos.
