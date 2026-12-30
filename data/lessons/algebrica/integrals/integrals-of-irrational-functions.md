## Introdução

As integrais de funções irracionais, em que a variável aparece sob um sinal de radical, podem ser bastante trabalhosas se não se conhecem as técnicas necessárias para calculá-las com comodidade. Em regra, nosso objetivo é reduzir a integral inicial a uma forma livre de radicais e transformar o problema em uma integral de uma função racional, cujo cálculo é bem mais simples.

Denote por $R(u,v)$ uma função racional nas duas indeterminadas $u$ e $v.$ Considere uma substituição $x=\chi(t)$ e faça $\psi(t)=\sqrt[n]{\varphi\big(\chi(t)\big)}.$ Se $\chi(t)$ e $\psi(t)$ são funções racionais de $t,$ a substituição racionaliza a integral e temos:

$$\int R\big(x,\sqrt[n]{\varphi(x)}\big) \ dx=\int R\big(\chi(t),\psi(t)\big)\chi'(t) \ dt$$

No que segue, toda substituição é entendida em um intervalo do domínio real em que um ramo dos radicais está fixado e os denominadores não se anulam. Essa convenção permite ler as identidades entre radicais e potências sem introduzir mudanças de sinal.

Esta é a fórmula do procedimento geral, mas convém ter em mente que nem toda função irracional admite uma primitiva elementar. Integrais como a de baixo pertencem à classe das integrais elípticas e não podem ser expressas em termos de funções elementares:

$$\int\frac{dx}{\sqrt{1-x^4}}$$

Todas as substituições discutidas neste verbete dizem respeito, portanto, apenas aos casos em que a racionalização é possível, e as integrais elípticas ficam para um tratamento separado. Antes de prosseguir, certifique-se de ter adquirido as principais técnicas de integração, pois, caso contrário, o que segue pode ser difícil de compreender.

## Radicais de expressões fracionárias lineares

Começamos com um caso relativamente simples, um integrando que é racional em $x$ e na raiz $n$-ésima de uma razão de dois binômios do primeiro grau:

$$\int R\left(x,\sqrt[n]{\frac{ax+b}{cx+d}}\right) \tag{1}dx$$

Antes de prosseguir, devemos impor a condição $ad-bc\neq0,$ que exclui o caso em que numerador e denominador são proporcionais. Se fossem, o radical se reduziria a um número e nenhuma substituição seria necessária. O ponto fica mais claro com o exemplo a seguir. Faça $a=2,$ $b=4,$ $c=1$ e $d=2,$ o que dá:

$$\sqrt{\frac{2x+4}{x+2}}=\sqrt2 \qquad x\neq-2$$

O radical é uma constante e o integrando já é racional apenas em $x$, de modo que nenhuma substituição é necessária. Como a sorte favorece poucos, encontram-se com mais frequência integrais que de fato exigem uma substituição, a qual, para $(1)$, consiste em substituir o radical por $t$:

$$t=\sqrt[n]{\frac{ax+b}{cx+d}}$$

A expressão anterior implica que:

$$t^n=\frac{ax+b}{cx+d}$$

Neste ponto resolvemos a segunda igualdade em relação a $x,$ e alguns passos algébricos elementares dão:

$$x=\frac{b-dt^n}{ct^n-a}$$

Esta é uma função racional de $t,$ e sua derivada também é. Desenvolvendo a derivada do quociente, o numerador se reduz à constante $ad-bc$ multiplicada por $nt^{n-1}$:

$$dx=\frac{n(ad-bc)t^{n-1}}{(ct^n-a)^2} \ dt$$

Dessa forma, a racionalização está completa.

- - -

Um caso frequente ocorre para $c=0$ e $d=1,$ quando um simples binômio do primeiro grau aparece sob o radical:

$$\int R\big(x,\sqrt[n]{ax+b}\big) \ dx \qquad t=\sqrt[n]{ax+b}$$

Aqui a substituição inversa é $x=(t^n-b)/a$ e o diferencial é $dx=(n/a)t^{n-1} \ dt.$

Quando o mesmo binômio aparece sob radicais de índices diferentes, uma única substituição racionaliza todos eles, desde que o expoente escolhido seja divisível por cada índice. A forma geral com vários radicais é a seguinte:

$$\int R\big(x,\sqrt[n_1]{ax+b},\dots,\sqrt[n_j]{ax+b}\big) \ dx$$

Aqui fazemos $t^m=ax+b$ com $m$ igual ao mínimo múltiplo comum de $n_1,\dots,n_j.$ Se $m$ é par, escolhemos $t\geq0.$ Cada raiz então se torna uma potência inteira de $t,$ pois $\sqrt[n_i]{ax+b}=t^{m/n_i}$ e o expoente $m/n_i$ é um inteiro pela forma como $m$ foi escolhido.

Para tornar o critério mais concreto, vamos aplicá-lo à seguinte integral:

$$\int\frac{dx}{\sqrt x+\sqrt[3]x}$$

Neste exemplo os índices dos radicais são 2 e 3, respectivamente, e seu mínimo múltiplo comum é 6. Fazendo $x=t^6$ com $t>0$, obtemos $dx=6t^5 \ dt,$ $\sqrt x=t^3$ e $\sqrt[3]x=t^2.$ Um cálculo curto dá:

$$\int\frac{6t^5}{t^3+t^2} \ dt=6\int\frac{t^3}{t+1} \ dt$$

O numerador agora tem grau maior que o denominador, então podemos aplicar a divisão de polinômios, que dá:

$$\frac{t^3}{t+1}=t^2-t+1-\frac{1}{t+1}$$

A integral é elementar e podemos prosseguir termo a termo:

$$6\left(\frac{t^3}{3}-\frac{t^2}{2}+t-\ln|t+1|\right)=2t^3-3t^2+6t-6\ln(t+1)$$

Como $t > 0$ podemos dispensar o valor absoluto dentro do logaritmo. Voltando agora à variável original, $t=\sqrt[6]x,$ logo $t^3=\sqrt x$ e $t^2=\sqrt[3]x$. A integral de que partimos é, portanto:

$$\int\frac{dx}{\sqrt x+\sqrt[3]x}=2\sqrt x-3\sqrt[3]x+6\sqrt[6]x-6\ln\big(\sqrt[6]x+1\big)+k$$

- - -

Tomemos um segundo exemplo e calculemos a seguinte integral:

$$\int\sqrt{\frac{x}{1-x}} \ dx \qquad 0\leq x<1$$

Os coeficientes são $a=1,$ $b=0,$ $c=-1,$ $d=1,$ logo $ad-bc=1$ e a substituição deve ser aplicada. Fazemos $t=\sqrt{x/(1-x)},$ de onde $t^2(1-x)=x,$ e obtemos:

$$x=\frac{t^2}{1+t^2} \qquad dx=\frac{2t}{(1+t^2)^2} \ dt$$

Neste ponto o integrando se torna uma função racional:

$$\int t\cdot\frac{2t}{(1+t^2)^2} \ dt=2\int\frac{t^2}{(1+t^2)^2} \ dt$$

Uma pequena digressão: tenha em mente que, em muitíssimos contextos, somar e subtrair a mesma quantidade dentro de uma expressão na qual você parece estar travado pode virar a situação. Um truque clássico, que os estudantes ou desconhecem ou têm dificuldade em manejar porque os cursos padrão de matemática o tratam como um enfeite quase supérfluo, é somar e subtrair 1. Em nosso exemplo, escrever $t^2=(1+t^2)-1$ decompõe o quociente na diferença entre $1/(1+t^2)$ e $1/(1+t^2)^2.$ O segundo termo se reduz ao caso $n=2$ da fórmula de redução para potências de um denominador quadrático, e obtemos:

$$\int\frac{dt}{(1+t^2)^2}=\frac{t}{2(1+t^2)}+\frac{1}{2}\arctan t$$

Para voltar agora à variável original, observe que $1+t^2=1/(1-x),$ logo $t/(1+t^2)=t(1-x)=\sqrt{x(1-x)}.$ O resultado é:

$$\int\sqrt{\frac{x}{1-x}} \ dx=\arctan\sqrt{\frac{x}{1-x}}-\sqrt{x(1-x)}+k$$

## A raiz quadrada de um trinômio quadrático

Passamos agora à família de integrais mais frequente, aquela em que um polinômio do segundo grau aparece sob o radical:

$$\int R\big(x,\sqrt{ax^2+bx+c}\big) \ dx$$

Devemos impor as condições $a\neq0$ e $b^2-4ac\neq0$ para excluir um caso degenerado. A primeira ferramenta a usar aqui é completar o quadrado, o que traz o trinômio de volta a uma das três formas canônicas tratadas na página sobre substituição trigonométrica. É melhor, porém, registrar primeiro as duas primitivas elementares que ocorrem em quase todo cálculo desta família. Escreva $Q(x)=ax^2+bx+c$ e $D=b^2-4ac,$ e observe que multiplicar $Q$ por $4a$ e completar o quadrado dá a identidade:

$$4aQ(x)=(2ax+b)^2-D$$

Esta relação sugere uma substituição linear $w=2ax+b,$ com $dw=2a \ dx$. Para $a>0$ a identidade dá $\sqrt{Q(x)}=\sqrt{w^2-D}/(2\sqrt a),$ e a integral se reduz à primitiva de $1/\sqrt{w^2-D}:$

$$\int\frac{dx}{\sqrt{ax^2+bx+c}}=\frac{1}{\sqrt a}\ln\left|2ax+b+2\sqrt a\sqrt{ax^2+bx+c}\right|+k$$

Para $a<0$ o radicando é positivo apenas em um intervalo limitado, e isso força o discriminante a ser positivo. A identidade agora dá $\sqrt{Q(x)}=\sqrt{D-w^2}/(2\sqrt{-a}),$ e a integral se reduz à primitiva do arco-seno:

$$\int\frac{dx}{\sqrt{ax^2+bx+c}}=-\frac{1}{\sqrt{-a}}\arcsin\frac{2ax+b}{\sqrt{b^2-4ac}}+k$$

Como $Q'(x)=2ax+b,$ todo binômio $mx+n$ se decompõe como combinação linear da derivada do trinômio e da constante 1:

$$mx+n=\frac{m}{2a}(2ax+b)+\left(n-\frac{mb}{2a}\right)$$

A primeira parcela produz uma integral imediata, pois seu numerador é exatamente a derivada do radicando e a primitiva de $Q'/\sqrt Q$ é $2\sqrt Q.$ A segunda nos leva de volta às duas fórmulas que acabamos de escrever, logo:

$$\int\frac{mx+n}{\sqrt{ax^2+bx+c}} \ dx=\frac{m}{a}\sqrt{ax^2+bx+c}+\left(n-\frac{mb}{2a}\right)\int\frac{dx}{\sqrt{ax^2+bx+c}}$$

## As substituições de Euler

As coisas nem sempre correm bem, porém. Completar o quadrado resolve apenas os casos em que o radical aparece sozinho no numerador ou no denominador. Quando $R$ em vez disso combina $x$ e o radical em uma fração arbitrária, a via trigonométrica leva à integral de uma função racional de seno e cosseno, que por sua vez exige a substituição de Weierstrass.

Nestes casos entram em cena as substituições de Euler, e elas racionalizam o integrando diretamente, sem passar por funções trigonométricas.

A primeira substituição exige $a>0$ e faz:

$$\sqrt{ax^2+bx+c}=t-x\sqrt a$$

Elevando ambos os lados ao quadrado, cancela-se o termo $ax^2$ e resta $bx+c=t^2-2\sqrt atx.$ Daqui se obtém $x$ como função racional de $t$:

$$x=\frac{t^2-c}{2\sqrt at+b}$$

Derivando o quociente obtém-se o diferencial, e levando a expressão de $x$ de volta à substituição obtém-se o radical:

$$dx=\frac{2\big(\sqrt at^2+bt+\sqrt ac\big)}{(2\sqrt at+b)^2} 
\ dt$$

$$\sqrt{ax^2+bx+c}=\frac{\sqrt at^2+bt+\sqrt ac}{2\sqrt at+b}$$

- - -

A segunda substituição exige $c>0$ e faz:

$$\sqrt{ax^2+bx+c}=xt+\sqrt c$$

Elevando ao quadrado, cancela-se o termo constante e resta $ax^2+bx=x^2t^2+2\sqrt cxt.$ Colocando $x$ em evidência, obtém-se a solução $x=0,$ que não determina a mudança de variáveis. Em um intervalo em que $x\neq0,$ dividimos por $x$ e obtemos uma equação do primeiro grau, logo:

$$x=\frac{2\sqrt ct-b}{a-t^2}$$

- - -

A terceira substituição exige que o trinômio tenha duas raízes reais distintas $\alpha$ e $\beta,$ isto é, $b^2-4ac>0.$ Nesse caso vale a fatoração:

$$ax^2+bx+c=a(x-\alpha)(x-\beta)$$

Fazemos então:

$$\sqrt{ax^2+bx+c}=t(x-\alpha)$$

Elevando tudo ao quadrado e dividindo pelo fator comum $x-\alpha$ obtemos:

$$x=\frac{a\beta-\alpha t^2}{a-t^2}$$

É útil saber que as três substituições se sobrepõem nos casos que cobrem. Quando $a>0$ a primeira se aplica. Quando $a<0$ o radicando é positivo apenas em um intervalo limitado e o discriminante é, portanto, positivo, o que torna a terceira aplicável. A primeira e a terceira bastam para cobrir todo trinômio cujo radicando não seja negativo em toda parte, enquanto a segunda é um atalho que vale a pena tomar quando $c>0,$ pois encurta os cálculos de modo apreciável.

- - -

Para esclarecer com um exemplo resolvido o que descrevemos até aqui, calculemos a seguinte integral por este método:

$$\int\frac{dx}{x\sqrt{x^2+x+1}}$$

O trinômio tem $a=1$ e $c=1,$ então podemos usar a primeira ou a segunda substituição (como o discriminante é igual a $-3,$ podemos descartar a terceira). Escolhemos a segunda e fazemos:

$$\sqrt{x^2+x+1}=xt+1$$

Elevando ao quadrado e cancelando o termo constante, resta $x^2+x=x^2t^2+2xt.$ Dividindo por $x$ obtemos $x+1=xt^2+2t,$ e portanto:

$$x=\frac{2t-1}{1-t^2}$$

A partir desta expressão obtemos o diferencial e o radical como funções racionais de $t$:

$$dx=\frac{2\big(t^2-t+1\big)}{(1-t^2)^2} \ dt$$

$$\sqrt{x^2+x+1}=xt+1=\frac{t^2-t+1}{1-t^2}$$

Substituindo os três fatores no integrando e efetuando o cálculo, obtemos:

$$
\begin{align}
\int\frac{dx}{x\sqrt{x^2+x+1}} &= \int\frac{1-t^2}{2t-1}\cdot\frac{1-t^2}{t^2-t+1}\cdot\frac{2\big(t^2-t+1\big)}{(1-t^2)^2} \ dt \\[6pt]
&= \int\frac{2}{2t-1} \ dt
\end{align}
$$

A integral final é igual a $\ln|2t-1|.$ Da substituição obtemos então $t=\big(\sqrt{x^2+x+1}-1\big)/x,$ logo $2t-1=\big(2\sqrt{x^2+x+1}-x-2\big)/x,$ e a primitiva é:

$$\int\frac{dx}{x\sqrt{x^2+x+1}}=\ln\left|\frac{2\sqrt{x^2+x+1}-x-2}{x}\right|+k$$

> Acredite que este procedimento é bem mais eficiente que a substituição trigonométrica, que em alguns casos pode complicar consideravelmente a integral original, tornando os cálculos muito mais longos ou até pouco praticáveis. O conselho, portanto, é aprender a manejar estes métodos com alguma segurança, pois os casos práticos a que se aplicam são bastante frequentes, de modo que podem se mostrar muito úteis, quando não decisivos, para resolver integrais que à primeira vista parecem bem trabalhosas.

## Numerador polinomial e coeficientes a determinar

Examinemos neste ponto um caso adicional, aquele em que o radical aparece apenas no denominador e o numerador é um polinômio. A boa notícia é que existe um método que dispensa completamente as substituições. Denote por $P_n$ um polinômio de grau $n$ e, como acima, seja $Q(x)=ax^2+bx+c$ o trinômio sob o radical. Procuramos uma primitiva da seguinte forma:

$$\int\frac{P_n(x)}{\sqrt{Q(x)}} \ dx=S_{n-1}(x)\sqrt{Q(x)}+\lambda\int\frac{dx}{\sqrt{Q(x)}}$$

$S_{n-1}$ é um polinômio de grau $n-1$ com coeficientes desconhecidos e $\lambda$ é uma constante. A integral à direita é uma das duas primitivas obtidas acima completando o quadrado, logo já é conhecida. Para determinar os coeficientes, derivamos a igualdade em relação a $x$ e multiplicamos ambos os lados por $\sqrt Q,$ operação que remove todo radical e deixa uma identidade entre polinômios:

$$P_n(x)=S_{n-1}'(x)Q(x)+\frac{1}{2}S_{n-1}(x)Q'(x)+\lambda$$

Os dois lados têm o mesmo grau $n,$ pois $S_{n-1}'$ tem grau $n-2$ e $Q$ tem grau 2, enquanto $S_{n-1}$ tem grau $n-1$ e $Q'$ tem grau 1. Comparando os coeficientes, obtêm-se $n+1$ equações lineares nas $n$ incógnitas de $S_{n-1}$ e em $\lambda,$ isto é, em $n+1$ incógnitas, e o sistema é resolvido sucessivamente a partir do grau mais alto. Vejamos um caso resolvido, que espero torne tudo menos nebuloso. Calculemos a seguinte integral:

$$\int\frac{x^2}{\sqrt{x^2+1}} \ dx$$

Aqui $n=2,$ logo $S_1(x)=Ax+B$ e a identidade entre polinômios se torna:

$$x^2=A\big(x^2+1\big)+\frac{1}{2}(Ax+B)(2x)+\lambda=2Ax^2+Bx+(A+\lambda)$$

Comparando os coeficientes, obtém-se $A=1/2$ do termo quadrático, $B=0$ do termo linear e $\lambda=-1/2$ do termo constante. A integral restante é o caso $a=1,$ $b=0,$ $c=1$ da fórmula para $a>0,$ que se reduz a $\ln\big(x+\sqrt{x^2+1}\big)$. A primitiva é, portanto:

$$\int\frac{x^2}{\sqrt{x^2+1}} \ dx=\frac{x}{2}\sqrt{x^2+1}-\frac{1}{2}\ln\big(x+\sqrt{x^2+1}\big)+k$$

## Diferenciais binomiais

A última família de integrais que veremos tem uma estrutura diferente das vistas até aqui, pois o radical se aplica a um binômio no qual a variável aparece com um expoente arbitrário. Um diferencial binomial é definido como uma expressão da forma:

$$x^m\big(a+bx^n\big)^p \ dx \qquad a,b\neq0, \quad m,n,p\in\mathbb{Q}, \quad n\neq0$$

A hipótese $n\neq0$ exclui o caso degenerado $n=0,$ em que o fator $(a+bx^n)^p$ é constante e a integral, quando definida, se reduz à integral de um monômio.

Fazendo $z=x^n,$ de onde $dz=nx^{n-1} \ dx,$ a integral é reescrita em uma forma que evidencia os expoentes $(m+1)/n-1$ e $p,$ dos quais depende a classificação abaixo:

$$\int x^m\big(a+bx^n\big)^p \ dx=\frac{1}{n}\int z^{\frac{m+1}{n}-1}(a+bz)^p \ dz$$

No caso geral a primitiva não é elementar de modo algum. O resultado que estabelece exatamente quando ela é, devido a Chebyshev (mas fora de nosso tratamento), diz respeito aos três números seguintes:

$$p \qquad \frac{m+1}{n} \qquad \frac{m+1}{n}+p$$

Basta observar que, nesses casos, a integral é expressável por meio de funções elementares se e somente se ao menos um destes três números for um inteiro.

+ Se $p$ é um inteiro, o integrando é racional nas potências de $x^{1/s},$ onde $s$ é o mínimo múltiplo comum dos denominadores de $m$ e $n,$ então fazemos $x=t^s.$
+ Se $(m+1)/n$ é um inteiro, fazemos $a+bx^n=t^s,$ onde $s$ é o denominador de $p.$
+ Se $(m+1)/n+p$ é um inteiro, fazemos $ax^{-n}+b=t^s,$ com o mesmo $s.$

- - -

O segundo caso é fácil de reconhecer. Considere, por exemplo:

$$\int\frac{\sqrt[3]{1+\sqrt[4]x}}{\sqrt x} \ dx \qquad x>0$$

Reescrita como diferencial binomial, ela tem $m=-1/2,$ $n=1/4$ e $p=1/3.$ O denominador de $p$ é igual a 3, e a substituição é $1+x^{1/4}=t^3,$ de onde:

$$x=\big(t^3-1\big)^4$$

$$dx=12t^2\big(t^3-1\big)^3 \ dt$$

$$\sqrt x=\big(t^3-1\big)^2$$

Podemos reescrever tudo como

$$
\begin{align}
\int\frac{t\cdot12t^2\big(t^3-1\big)^3}{\big(t^3-1\big)^2} \ dt &= 12\int\big(t^6-t^3\big) \ dt \\[6pt]
&= \frac{12t^7}{7}-3t^4
\end{align}
$$

Voltando à variável original com $t=\sqrt[3]{1+\sqrt[4]x}$ obtemos:

$$\int\frac{\sqrt[3]{1+\sqrt[4]x}}{\sqrt x} \ dx=\frac{12}{7}\big(1+\sqrt[4]x\big)^{7/3}-3\big(1+\sqrt[4]x\big)^{4/3}+k$$

Um pouco trabalhoso, como você viu, mas factível.

- - -

O terceiro caso é o menos imediato de reconhecer, pois a condição envolve uma soma e não um único expoente. Tome, por exemplo:

$$\int\frac{dx}{x^4\sqrt{1+x^2}} \qquad x>0$$

Os expoentes são $m=-4,$ $n=2$ e $p=-1/2.$ Nem $p$ nem $(m+1)/n=-3/2$ é um inteiro, enquanto a soma $(m+1)/n+p=-2$ é, então fazemos $x^{-2}+1=t^2$ com $t>1.$ Desta relação $x^2=1/(t^2-1),$ e derivando obtemos:

$$dx=-t\big(t^2-1\big)^{-3/2} \ dt$$

$$\sqrt{1+x^2}=\frac{t}{\sqrt{t^2-1}}$$

Simplificando as potências de $t^2-1,$ o integrando se reduz mais uma vez a um polinômio, e portanto:

$$
\begin{align}
\int\frac{dx}{x^4\sqrt{1+x^2}} &= \int\big(t^2-1\big)^2\cdot\frac{\sqrt{t^2-1}}{t}\cdot\Big({-t}\big(t^2-1\big)^{-3/2}\Big) \ dt \\[6pt]
&= -\int\big(t^2-1\big) \ dt \\[6pt]
&= t-\frac{t^3}{3}
\end{align}
$$

Voltando à substituição original, com $t=\sqrt{1+x^2}/x$ e colocando o radical em evidência como fator comum, obtemos:

$$\int\frac{dx}{x^4\sqrt{1+x^2}}=\frac{\big(2x^2-1\big)\sqrt{1+x^2}}{3x^3}+k$$

## Observações sobre a escolha da substituição

Podemos resumir a escolha do critério a usar nos seguintes pontos.

+ Para raízes de um binômio do primeiro grau, incluindo raízes de índices diferentes, faça $t^m=ax+b$ com $m$ o mínimo múltiplo comum dos índices.
+ Para a raiz de uma razão de dois binômios do primeiro grau, faça $t$ igual ao radical, após verificar que $ad-bc\neq0.$
+ Para a raiz quadrada de um trinômio quadrático aparecendo sozinha, complete o quadrado e aplique a substituição trigonométrica, ou use as duas fórmulas diretas obtidas acima.
+ Para a raiz de um trinômio dentro de uma expressão racional arbitrária, escolha entre as três substituições de Euler conforme o sinal de $a,$ o sinal de $c$ e o discriminante.
+ Para um polinômio dividido pela raiz quadrada de um trinômio, aplique o método dos coeficientes a determinar.
+ Para uma potência de $x$ multiplicada por uma potência de um binômio em $x^n,$ verifique o critério de Chebyshev e escolha entre as três substituições correspondentes.

Uma integral pode se enquadrar em mais de um item da lista e, nesse caso, a decisão é melhor tomada com base no comprimento dos cálculos que cada caminho envolve. Isso, é claro, não é imediato de antemão, mas com um pouco de experiência torna-se razoavelmente fácil ver qual substituição é preferível.

> Fora destas famílias, uma primitiva elementar não existe em geral. Se $P$ é um polinômio de grau 3 ou 4 sem raízes múltiplas, a integral $\int \frac{dx}{\sqrt{P(x)}}$ é uma integral elíptica. A mera presença de $\sqrt{P(x)}$ no integrando não basta para descartar uma primitiva elementar, pois raízes múltiplas ou numeradores particulares podem reduzir a integral a formas elementares. Integrais elípticas aparecem, por exemplo, no cálculo do comprimento de um arco de elipse, e são estudadas como funções especiais.
