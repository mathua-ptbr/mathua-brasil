# Hipersuperfícies afins

Uma hipersuperfície afim é o conjunto de zeros de um único polinômio não constante no espaço afim. Apesar da simplicidade de uma única equação, as hipersuperfícies exibem os principais fenômenos da geometria algébrica: redutibilidade quando o polinômio se fatora, singularidades onde todas as derivadas parciais se anulam e dimensão caindo exatamente em uma unidade sobre um corpo. Contar monômios e pontos em hipersuperfícies fornece verificações computacionais diretas dessas propriedades estruturais.

## Definições e hipóteses

Seja $k$ um corpo e seja $0\neq f\in k[x_1,\dots,x_n]$ um polinômio não constante. A hipersuperfície afim definida por $f$ é
$$H_f=V(f)=\{P\in k^n:f(P)=0\}.$$
Geralmente exige-se que o polinômio seja livre de quadrados, de modo que $I(H_f)=(f)$ seja radical, embora o próprio conjunto de zeros não dependa da remoção de fatores repetidos.

**Definição.** O grau de $H_f$ é o grau total de um polinômio definidor $f$ livre de quadrados. Para $k$ algebricamente fechado, o ideal principal $(f)$ é primo se e somente se $f$ é irredutível no domínio de fatoração única $k[x_1,\dots,x_n]$. Um ponto $P\in H_f$ é liso quando o gradiente $\nabla f(P)=(\partial f/\partial x_1(P),\dots,\partial f/\partial x_n(P))$ é não nulo; caso contrário, $P$ é singular.

## Teorema e demonstração

**Teorema.** Seja $k$ algebricamente fechado e seja $f\in k[x_1,\dots,x_n]$ um polinômio não nulo e não invertível. Então toda componente irredutível de $V(f)$ tem dimensão $n-1$. Se $f$ é irredutível, então $V(f)$ é irredutível de dimensão $n-1$, e $I(V(f))=(f)$.

**Esboço da demonstração.** O anel de coordenadas $k[x_1,\dots,x_n]/(f)$ tem dimensão de Krull $n-1$ pelo teorema do ideal principal, pois $f$ é não invertível em um anel de polinômios de dimensão $n$. Seus ideais primos minimais correspondem às componentes irredutíveis de $V(f)$, e cada primo minimal sobre um ideal principal não nulo tem altura um, logo toda componente tem codimensão um. Quando $f$ é irredutível, o ideal principal é primo e o quociente é um domínio, portanto o conjunto de zeros é irredutível. Essa derivação usa a dimensão dos anéis de polinômios e o teorema da altura para ideais principais.

Para $n=2$, o resultado se especializa para curvas afins planas: toda curva plana irredutível tem dimensão um, enquanto o próprio plano tem dimensão dois.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Considere $H=V(y^2-x^3)\subset\mathbb{A}^2_k$ sobre um corpo algebricamente fechado de característica diferente de 2 e de 3. O polinômio $f=y^2-x^3$ é irredutível em $k[x,y]$ porque, como polinômio em $y$ sobre $k(x)$, tem grau dois e $x^3$ não é um quadrado em $k(x)$, já que sua valuação em $x$ é ímpar. Equivalentemente, a aplicação $k[x,y]/(y^2-x^3)\to k[t]$ que envia $x\mapsto t^2$ e $y\mapsto t^3$ é injetora e seu corpo de frações é $k(t)$, logo o quociente é um domínio. Assim, $H$ é uma curva irredutível. As derivadas parciais são $f_x=-3x^2$ e $f_y=2y$, que se anulam simultaneamente apenas em $(0,0)$, portanto a cúspide é singular na origem e lisa nos demais pontos.

**Contraexemplo.** Uma hipersuperfície não precisa ser lisa: a cúspide $y^2=x^3$ acima tem um ponto singular em $(0,0)$ onde o gradiente se anula. Além disso, uma hipersuperfície não precisa ser irredutível: $V(x^2-y^2)=V(x-y)\cup V(x+y)$ é a união de duas retas sobre um corpo de característica diferente de 2, logo seu polinômio definidor se fatora e o conjunto de zeros tem duas componentes.

**Erro comum.** Escrever $V(x^2)=V(x)$ é correto como conjuntos, mas errado como cálculo de ideal radical: o polinômio livre de quadrados é $x$, e o anel de coordenadas da hipersuperfície reduzida é $k[x]/(x)$, não $k[x]/(x^2)$. Confundir o conjunto de zeros com uma estrutura de esquema não reduzido faz com que cálculos de dimensão e de interseção retenham nilpotentes que são invisíveis nos pontos.

## Conceitos relacionados

Esta lição se apoia em conjuntos algébricos afins e fatoração de polinômios. Ela prepara hipersuperfícies projetivas, o teorema de Bézout para curvas e lugares singulares definidos por ideais jacobianos.
