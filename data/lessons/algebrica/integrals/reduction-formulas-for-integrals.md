# Fórmulas de redução para integrais

## Introdução

As fórmulas de redução apresentadas a seguir podem tornar muito mais fáceis de calcular integrais que, à primeira vista, parecem difíceis. Elas são úteis para calcular certas integrais envolvendo funções exponenciais ou trigonométricas.

Em geral, antes de apresentar as fórmulas, organizamos integrais relacionadas em famílias indexadas cujos membros denotamos por $I_n.$ Essa notação simplifica os cálculos, pois permite trabalhar com um expoente geral. No que segue, $n$ sempre denota um número inteiro não negativo, a menos que uma família específica exija uma restrição mais forte. Considere, por exemplo, as duas integrais a seguir:

$$\int \sin^3 x dx \quad \text{ou} \quad \int \sin^5 x dx$$

Podemos considerar ambas como membros da seguinte família:

$$I_n=\int\sin^nx \ dx$$

Essa generalização permite realizar o cálculo uma única vez para um expoente geral $n,$ em vez de repeti-lo separadamente para $n=3$ e $n=5.$ Essa abordagem é útil porque reduz significativamente a quantidade de cálculos em problemas envolvendo integrais desse tipo.

As fórmulas de redução consideradas neste texto têm a forma:

$$I_n=g_n(x)+\lambda_nI_{n-k} \tag{1}$$

+ O termo $g_n(x)$ é o termo explícito produzido pela redução
+ O coeficiente $\lambda_n$ depende do índice, mas não da variável
+ O número inteiro $k\geq1$ é o passo pelo qual o índice é reduzido.

No que segue, toda igualdade entre integrais indefinidas é entendida a menos de uma constante aditiva. De modo equivalente, para cada família escolhemos primitivas compatíveis com a recorrência e adicionamos a constante arbitrária apenas ao resultado final.

O método ficará claro nas seções a seguir. Como costuma acontecer em matemática, porém, nem sempre ele é tão conveniente quanto esta introdução pode sugerir. Uma fórmula de redução geralmente é útil quando o expoente é suficientemente alto para que a integração por partes ou outra manipulação direta se torne longa; para expoentes baixos, nem sempre é a melhor escolha.

## Produtos de potências de $x$ com $e^{ax}$, $\sin x$ e $\cos x$

Começamos com integrais formadas pela multiplicação de $x^n$ por uma exponencial, e definimos $J_n$ por:

$$J_n=\int x^ne^{ax} \ dx \qquad a\neq0, \quad n\geq0$$

O fator $e^{ax}$ é fácil de integrar, enquanto derivar $x^n$ diminui seu grau. Aplicamos, portanto, a integração por partes com $u=x^n$ e $dv=e^{ax} \ dx.$ Isso dá $du=nx^{n-1} \ dx$ e $v=e^{ax}/a,$ de modo que a fórmula de integração por partes fornece:

$$J_n=\frac{x^ne^{ax}}{a}-\frac{n}{a}J_{n-1} \qquad n\geq1 \tag{2}$$

Para $n=0,$ o caso base é $J_0=e^{ax}/a.$ Como exemplo, calculamos a seguinte integral:

$$\int x^3e^x \ dx$$

Aplicando a relação $(2)$ iterativamente, obtemos:

$$
\begin{align}
J_3 &= x^3e^x-3J_2 \\[6pt]
J_2 &= x^2e^x-2J_1 \\[6pt]
J_1 &= xe^x-J_0 \\[6pt]
J_0 &= e^x
\end{align}
$$

Partindo da última linha, encontramos $J_1=xe^x-e^x$ e então $J_2=x^2e^x-2xe^x+2e^x.$ Substituindo $J_2$ na primeira linha e colocando $e^x$ em evidência, obtemos:

$$\int x^3e^x \ dx=e^x(x^3-3x^2+6x-6)+c$$

Para $n$ geral, a forma fechada tem coeficientes dados pelas razões de fatoriais que surgem da diferenciação sucessiva de $x^n$:

$$\int x^ne^{ax} \ dx=e^{ax}\sum_{k=0}^{n}(-1)^k\frac{n!}{(n-k)!}\frac{x^{n-k}}{a^{k+1}}+c \tag{3}$$

- - -

Substituir a exponencial por seno ou cosseno muda um pouco a situação. Tomando $u=x^n$ e $dv=\sin x \ dx$ surge o cosseno, e uma segunda integração por partes retorna a uma integral envolvendo seno:

$$\int x^n\sin x \ dx=-x^n\cos x+nx^{n-1}\sin x-n(n-1)\int x^{n-2}\sin x \ dx \qquad n\geq2$$

Há agora dois casos base: para $n$ par, a recorrência termina em $\int\sin x \ dx,$ e para $n$ ímpar, em $\int x\sin x \ dx.$

## Potências de seno e cosseno

Consideramos em seguida potências inteiras do seno. Defina $S_n$ por:

$$S_n=\int\sin^nx \ dx \qquad n\geq0$$

Escrevemos o integrando como $\sin^{n-1}x\cdot\sin x$ e tomamos $u=\sin^{n-1}x$ e $dv=\sin x \ dx,$ de onde $du=(n-1)\sin^{n-2}x\cos x \ dx$ e $v=-\cos x.$ A integração por partes permite reescrever a integral como:

$$S_n=-\sin^{n-1}x\cos x+(n-1)\int\sin^{n-2}x\cos^2x \ dx$$

A integral à direita não pertence à família porque contém $\cos^2x.$ Substituindo a identidade trigonométrica fundamental $\cos^2x=1-\sin^2x$ separa a integral em dois membros da família, com índices $n-2$ e $n,$ respectivamente:

$$S_n=-\sin^{n-1}x\cos x+(n-1)S_{n-2}-(n-1)S_n$$

Passando o termo $(n-1)S_n$ para o lado esquerdo e dividindo por $n,$ obtemos:

$$S_n=-\frac{\sin^{n-1}x\cos x}{n}+\frac{n-1}{n}S_{n-2} \qquad n\geq2 \tag{4}$$

O caso do cosseno é análogo. Tomando $u=\cos^{n-1}x$ e $dv=\cos x \ dx,$ obtemos a contraparte de $(4)$:

$$C_n=\int\cos^nx \ dx=\frac{\cos^{n-1}x\sin x}{n}+\frac{n-1}{n}C_{n-2} \qquad n\geq2 \tag{5}$$

Determinamos agora os dois casos base de cada família. Para a família do seno, temos $S_0=x$ e $S_1=-\cos x,$ enquanto para a família do cosseno temos $C_0=x$ e $C_1=\sin x.$ Aplicamos $(4)$ a $\int\sin^4x \ dx,$ em que o primeiro passo reduz o índice a dois e o segundo a zero:

$$
\begin{align}
S_4 &= -\frac{\sin^3x\cos x}{4}+\frac{3}{4}S_2 \\[6pt]
S_2 &= -\frac{\sin x\cos x}{2}+\frac{1}{2}S_0 \\[6pt]
S_0 &= x
\end{align}
$$

Substituindo $S_2$ na primeira linha e reorganizando os termos, obtemos a primitiva:

$$\int\sin^4x \ dx=-\frac{\sin^3x\cos x}{4}-\frac{3\sin x\cos x}{8}+\frac{3x}{8}+c$$

Para expoentes ímpares, $(4)$ continua válida, mas é preferível colocar $\sin x$ em evidência e usar a identidade trigonométrica fundamental para expressar o fator restante em termos do cosseno. Uma única substituição calcula então a integral, como mostrado na discussão sobre integrais de funções trigonométricas. A fórmula de redução é mais útil para expoentes pares, para os quais a identidade fundamental não reduz o expoente.

## Potências de $\tan x$ e $\ln x$

Consideramos em seguida potências da tangente, para as quais basta uma identidade algébrica. Não é necessária integração por partes. Considere a seguinte família:

$$T_n=\int\tan^nx \ dx \qquad n\geq0$$

Usando $\tan^2x=\sec^2x-1,$ obtida dividindo a identidade trigonométrica fundamental por $\cos^2x,$ obtemos:

$$
\begin{align}
T_n &= \int\tan^{n-2}x(\sec^2x-1) \ dx \\[6pt]
    &= \int\tan^{n-2}x\sec^2x \ dx-T_{n-2}
\end{align}
$$

A primeira integral é calculada diretamente pela substituição $u=\tan x,$ pois $du=\sec^2x \ dx.$ Assim:

$$T_n=\frac{\tan^{n-1}x}{n-1}-T_{n-2} \qquad n\geq2 \tag{6}$$

Os casos base são $T_0=x$ e $T_1=-\ln|\cos x|.$ O coeficiente em $(6)$ é igual a $-1$ e não depende do índice, de modo que a recorrência produz uma soma alternada de potências da tangente. Ela termina em $T_0=x$ para $n$ par e em $T_1=-\ln|\cos x|$ para $n$ ímpar. Para $n=4,$ a recorrência dá $T_4=\tan^3x/3-T_2$ e então $T_2=\tan x-T_0,$ logo:

$$\int\tan^4x \ dx=\frac{\tan^3x}{3}-\tan x+x+c$$

- - -

Para potências da função logarítmica, voltamos à integração por partes. Defina $L_n$ por:

$$L_n=\int\ln^nx \ dx \qquad n\geq0$$

Consideramos o integrando como $\ln^nx\cdot1$ e aplicamos integração por partes com $u=\ln^nx$ e $dv=dx.$ Como $v=x$ e $du=n\ln^{n-1}x/x \ dx,$ o fator $x$ de $v$ cancela o denominador em $du,$ dando:

$$L_n=x\ln^nx-nL_{n-1} \qquad n\geq1 \tag{7}$$

O caso base é $L_0=x.$ A recorrência tem a mesma estrutura que $(2).$ Para $n=3,$ a aplicação repetida dá $L_3=x\ln^3x-3L_2,$ $L_2=x\ln^2x-2L_1,$ e $L_1=x\ln x-x,$ logo:

$$\int\ln^3x \ dx=x\ln^3x-3x\ln^2x+6x\ln x-6x+c$$

Os coeficientes 1,3,6,6 são os mesmos do exemplo com a exponencial, e a coincidência não é acidental. A substituição $x=e^t$ transforma $dx$ em $e^t \ dt$ e $\ln^nx$ em $t^n,$ de modo que a integral que define $L_n$ se torna o caso $a=1$ de $J_n,$ com $t$ como variável de integração. As relações $(2)$ e $(7)$ correspondem-se sob essa substituição.

## Potências de um denominador quadrático

A última família surge na integração de funções racionais e tem uma estrutura diferente das famílias anteriores. O procedimento é mais trabalhoso, mas vale a pena apresentá-lo porque integrais desse tipo são bastante comuns:

$$I_n=\int\frac{dx}{(x^2+a^2)^n} \qquad a\neq0, \quad n\geq1$$

O caso base é a integral padrão do arco-tangente:

$$I_1=\frac{1}{a}\arctan\frac{x}{a}$$

Tomamos $u=(x^2+a^2)^{-n}$ e $dv=dx,$ logo $v=x$ e $du=-2nx(x^2+a^2)^{-n-1} \ dx.$ A integração por partes produz:

$$I_n=\frac{x}{(x^2+a^2)^n}+2n\int\frac{x^2}{(x^2+a^2)^{n+1}} \ dx$$

Expressamos a integral à direita em termos da família escrevendo $x^2=(x^2+a^2)-a^2$ e separando a fração em dois termos. O primeiro termo se reduz a $I_n,$ enquanto o segundo é $-a^2I_{n+1},$ dando:

$$\int\frac{x^2}{(x^2+a^2)^{n+1}} \ dx=I_n-a^2I_{n+1}$$

Substituindo e agrupando os termos $I_n,$ obtemos:

$$I_n=x(x^2+a^2)^{-n}+2nI_n-2na^2I_{n+1}$$

Resolvendo para $I_{n+1},$ obtemos a fórmula de redução:

$$I_{n+1}=\frac{1}{2na^2}\left[\frac{x}{(x^2+a^2)^n}+(2n-1)I_n\right] \tag{8}$$

Esta é a única recorrência acima que é escrita inicialmente com a integral de índice mais alto no lado esquerdo. Derivar a potência negativa $(x^2+a^2)^{-n}$ muda o expoente para $-n-1,$ aumentando seu valor absoluto. Deslocando o índice, obtemos a forma descendente, válida para $n\geq2$:

$$I_n=\frac{1}{2(n-1)a^2}\left[\frac{x}{(x^2+a^2)^{n-1}}+(2n-3)I_{n-1}\right]$$

Em qualquer das formas, a recorrência está ancorada no caso base $I_1,$ a integral do arco-tangente. O primeiro passo dá a fórmula frequentemente usada para $I_2$:

$$I_2=\frac{x}{2a^2(x^2+a^2)}+\frac{1}{2a^3}\arctan\frac{x}{a}+c$$

A fórmula $(8)$ calcula os termos de numerador constante que surgem após a decomposição em frações parciais de uma função racional com um fator quadrático irredutível repetido. Quando o denominador contém $(x^2+bx+c)^k$ com discriminante negativo, a decomposição contém um termo para cada potência do fator, de um até $k,$ cada um com numerador linear:

$$\frac{A_1x+B_1}{x^2+bx+c}+\frac{A_2x+B_2}{(x^2+bx+c)^2}+\dots+\frac{A_kx+B_k}{(x^2+bx+c)^k}$$

Todo numerador pode ser escrito como um múltiplo da derivada do denominador mais uma constante. A parte proporcional à derivada é integrada por substituição e dá uma potência do denominador, ou um logaritmo quando o expoente é um. Após completar o quadrado, a parte constante se reduz a uma integral da forma $I_j,$ pois a substituição $u=x+b/2$ coloca o denominador na forma $u^2+a^2$ com $a^2=c-b^2/4,$ positivo porque o discriminante é negativo.

Um exemplo deixa a ideia clara. Para $j=2,$ o numerador já é a soma da derivada do denominador com uma constante, de modo que a integral se separa imediatamente em dois termos:

$$\int\frac{2x+3}{(x^2+4)^2} \ dx=\int\frac{2x}{(x^2+4)^2} \ dx+3\int\frac{dx}{(x^2+4)^2}$$

Para a primeira integral, tome $u=x^2+4,$ de modo que $du=2x \ dx$ e a integral se torna $\int u^{-2} \ du=-1/u.$ A segunda é $3I_2$ com $a=2,$ então a fórmula que acabamos de deduzir dá:

$$I_2=x/\big(8(x^2+4)\big)+\frac{1}{16}\arctan(x/2).$$

Somando as duas contribuições e combinando os termos racionais sobre um denominador comum, obtemos:

$$\int\frac{2x+3}{(x^2+4)^2} \ dx=\frac{3x-8}{8(x^2+4)}+\frac{3}{16}\arctan\frac{x}{2}+c$$

## Recorrências para integrais definidas

Para integrais definidas, a integração por partes dá:

$$\int_a^b u \ dv=\Big[uv\Big]_a^b-\int_a^b v \ du$$

Para integrais definidas, toda fórmula de redução se torna uma recorrência entre valores numéricos. O termo $g_n$ em $(1)$ contribui com $g_n(b)-g_n(a).$ Quando essa diferença se anula, a recorrência tem coeficientes puramente numéricos e toda a família é determinada apenas pelos casos base.

O exemplo padrão é a integral de $\sin^nx$ sobre $[0,\pi/2].$ O termo explícito em $(4)$ é $-\sin^{n-1}x\cos x/n.$ Ele se anula em 0 por causa do fator seno e em $\pi/2$ por causa do fator cosseno, de modo que a recorrência se reduz a:

$$\int_0^{\pi/2}\sin^nx \ dx=\frac{n-1}{n}\int_0^{\pi/2}\sin^{n-2}x \ dx \qquad n\geq2 \tag{9}$$

Os dois casos base são $\int_0^{\pi/2}dx=\pi/2$ e $\int_0^{\pi/2}\sin x \ dx=1.$ A recorrência preserva a paridade do índice, de modo que o valor para $n$ par mantém o fator $\pi/2,$ enquanto para $n$ ímpar ele é um número racional. Para $n=4$ e $n=5,$ por exemplo, obtemos:

$$\int_0^{\pi/2}\sin^4x \ dx=\frac{3}{4}\cdot\frac{1}{2}\cdot\frac{\pi}{2}=\frac{3\pi}{16}$$

$$\int_0^{\pi/2}\sin^5x \ dx=\frac{4}{5}\cdot\frac{2}{3}=\frac{8}{15}$$

A mudança de variável $u=\pi/2-x$ troca seno e cosseno e leva o intervalo em si mesmo, de modo que as duas integrais definidas coincidem para todo $n.$ Aplicando $(5)$ sobre o mesmo intervalo, obtemos a mesma sequência de valores.

> As integrais em $(9)$ são chamadas de integrais de Wallis. Sua monotonicidade, seu comportamento assintótico e o produto infinito associado são propriedades da sequência, e não da técnica de integração, por isso são tratados separadamente.
