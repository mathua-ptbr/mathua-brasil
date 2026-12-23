## Definição

A exponencial real é uma bijeção de $\mathbb{R}$ em $(0,\infty),$ e sua função inversa é o logaritmo real. A exponencial complexa tem período $2\pi i,$ portanto não é injetora em $\mathbb{C}.$ Para todo $w\in\mathbb{C}$ e todo inteiro $k\in\mathbb{Z},$ temos:

$$e^{w+2k\pi i}=e^w$$

Dois números complexos que diferem por um múltiplo inteiro de $2\pi i$ têm a mesma exponencial. Fixe um número complexo não nulo $z.$ Toda solução $w\in\mathbb{C}$ da equação a seguir é chamada de logaritmo complexo de $z:$

$$e^w=z$$

Para resolver essa equação, escreva $w=u+iv$ com $u,v\in\mathbb{R},$ e escreva $z$ na forma exponencial como $z=re^{i\theta},$ em que $r=|z|>0$ e $\theta$ é um argumento de $z.$ A exponencial de $w$ é:

$$e^w=e^{u+iv}=e^u(\cos v+i\sin v)$$

A igualdade $e^w=z$ vale exatamente quando $e^u=r$ e $v=\theta+2k\pi$ para algum $k\in\mathbb{Z}.$ Como $e^u=r,$ temos $u=\ln r.$ O conjunto completo de logaritmos de $z$ é:

$$\log z:=\{\ \ln|z|+i(\theta+2k\pi)\mid k\in\mathbb{Z}\ \}$$

Escolher outro argumento $\theta+2m\pi$ não altera esse conjunto, porque o índice $k$ então se desloca pelo inteiro $m.$ Todos os logaritmos de um $z$ fixo têm parte real $\ln|z|,$ e suas partes imaginárias diferem por múltiplos inteiros de $2\pi.$ No plano complexo, eles estão sobre a reta vertical cuja coordenada real é $\ln|z|,$ igualmente espaçados a uma distância $2\pi.$

Para todo $u$ finito, o módulo $|e^{u+iv}|=e^u$ é positivo. A exponencial complexa nunca se anula, portanto o número 0 não tem logaritmo complexo.

## O logaritmo principal

Uma escolha padrão de valor único usa o argumento principal. Para $z\neq0,$ o número $\mathrm{Arg}(z)$ é o único argumento no intervalo $(-\pi,\pi].$ O logaritmo principal é:

$$\mathrm{Log}(z):=\ln|z|+i\mathrm{Arg}(z)$$

A notação com maiúscula $\mathrm{Log}$ é o valor selecionado, enquanto a notação com minúscula $\log z$ é o conjunto completo. No eixo real positivo, a definição coincide com o logaritmo natural real. Se $x>0,$ então $\mathrm{Arg}(x)=0$ e $\mathrm{Arg}(-x)=\pi,$ de modo que os valores principais correspondentes são:

$$\mathrm{Log}(x)=\ln x,\qquad \mathrm{Log}(-x)=\ln x+i\pi$$

O número $z=-\sqrt{3}-i$ está no terceiro quadrante. Seu módulo e argumento principal são:

$$
\begin{align}
|z|&=\sqrt{(-\sqrt{3})^2+(-1)^2}=2\\[6pt]
\mathrm{Arg}(z)&=-\frac{5\pi}{6}
\end{align}
$$

Seu logaritmo principal é:

$$\mathrm{Log}(-\sqrt{3}-i)=\ln 2-\frac{5\pi i}{6}$$

Todos os logaritmos de $-\sqrt{3}-i$ são:

$$\log(-\sqrt{3}-i)=\left\{\ \ln 2+i\left(-\frac{5\pi}{6}+2k\pi\right)\mid k\in\mathbb{Z}\ \right\}$$

O valor para $k=0$ é o principal, e todo outro valor difere dele por $2k\pi i.$

- - -

O logaritmo principal é uma inversa à direita da exponencial nos números complexos não nulos:

$$e^{\mathrm{Log}(z)}=z$$

A identidade inversa na outra ordem vale apenas em uma faixa horizontal. Se $w=x+iy,$ seja $k$ o único inteiro para o qual $-\pi<y-2k\pi\leq\pi.$ Então:

$$\mathrm{Log}(e^w)=w-2k\pi i$$

A igualdade $\mathrm{Log}(e^w)=w$ vale exatamente quando $-\pi<\mathrm{Im}(w)\leq\pi.$ Nessa faixa horizontal semiaberta, o logaritmo principal é a inversa da exponencial.

## Ramos logarítmicos e cortes de ramificação

Seja $U$ um subconjunto aberto e conexo de $\mathbb{C}^{*}:=\mathbb{C}\setminus\{\ 0\ \}.$ Um ramo logarítmico em $U$ é uma função contínua $L:U\to\mathbb{C}$ tal que a identidade a seguir vale para todo $z\in U:$

$$e^{L(z)}=z$$

Não existe ramo logarítmico em todo o plano perfurado $\mathbb{C}^{*}.$ Se tal ramo $L$ existisse, a parametrização da circunferência unitária por $z=e^{it},$ com $0\leq t\leq2\pi,$ definiria a função contínua:

$$h(t):=L(e^{it})-it$$

Para todo $t,$ tem-se $e^{h(t)}=1,$ logo $h(t)$ pertence ao conjunto discreto $2\pi i\mathbb{Z}.$ Uma função contínua de um intervalo em um conjunto discreto é constante. Ambos os extremos do caminho são o ponto 1, porque $e^0=e^{2\pi i}=1,$ mas:

$$h(0)=L(1),\qquad h(2\pi)=L(1)-2\pi i$$

Os dois valores diferem por $2\pi i,$ o que contradiz a constância. Ao longo de uma volta completa na circunferência unitária, um argumento contínuo varia $2\pi,$ embora o ponto inicial e o final sejam ambos 1.

- - -

Um corte de ramificação é uma curva removida que impede tal volta. Depois que uma semirreta da origem ao infinito é removida, o plano restante tem uma escolha contínua de argumento. Fixe um ângulo $\beta$ e remova a semirreta:

$$R_{\beta}:=\{\ re^{i\beta}\mid r\geq0\ \}$$

Todo ponto de $\mathbb{C}\setminus R_{\beta}$ tem um único argumento $\mathrm{Arg}_{\beta}(z)$ no intervalo $(\beta,\beta+2\pi).$ O ramo para esse intervalo é:

$$L_{\beta}(z):=\ln|z|+i\mathrm{Arg}_{\beta}(z)$$

Para $\beta=-\pi,$ a semirreta removida é o eixo real não positivo e os ângulos selecionados estão em $(-\pi,\pi).$ Esse ramo é o ramo principal em:

$$\mathbb{C}\setminus(-\infty,0]$$

O valor principal $\mathrm{Log}(z)$ é definido ponto a ponto para todo $z\neq0,$ incluindo os números reais negativos. Sua restrição ao plano cortado é contínua e complexamente diferenciável, portanto essa restrição é o ramo principal. Em todo o plano perfurado $\mathbb{C}^{*},$ o valor principal não é um ramo logarítmico.

Para um $x<0$ fixo, os valores em lados opostos do corte têm os limites:

$$
\begin{align}
\lim_{y\to0^+}\mathrm{Log}(x+iy)&=\ln|x|+i\pi\\[6pt]
\lim_{y\to0^-}\mathrm{Log}(x+iy)&=\ln|x|-i\pi
\end{align}
$$

O salto através do eixo real negativo é $2\pi i.$ Com um corte de ramificação diferente, o salto ocorre em uma curva diferente. Nenhum domínio de um ramo de valor único pode conter um caminho fechado que dá um número não nulo de voltas em torno da origem.

Se $L_1$ e $L_2$ são dois ramos no mesmo domínio conexo, sua diferença tem valores em $2\pi i\mathbb{Z},$ porque $e^{L_1(z)-L_2(z)}=1.$ A diferença é contínua, e o domínio é conexo, logo ela é constante. Essa constante tem a forma $2m\pi i$ para algum inteiro fixo $m:$

$$L_1(z)-L_2(z)=2m\pi i$$

## Identidades logarítmicas e suas restrições

Para o logaritmo multivalente, a lei do produto é uma igualdade de conjuntos. Para $z_1$ e $z_2$ não nulos, tem-se:

$$\log(z_1z_2)=\log z_1+\log z_2$$

O lado direito é o conjunto de todas as somas de um logaritmo de cada fator. Se $\theta_1$ e $\theta_2$ são argumentos de $z_1$ e $z_2,$ essas somas têm a forma:

$$\ln|z_1|+\ln|z_2|+i(\theta_1+\theta_2+2k\pi)$$

Como $|z_1z_2|=|z_1||z_2|$ e $\theta_1+\theta_2$ é um argumento de $z_1z_2,$ esses são exatamente os logaritmos do produto.

Para valores principais, a mesma fórmula pode falhar porque a soma de dois argumentos principais pode sair de $(-\pi,\pi].$ A fórmula correta é:

$$\mathrm{Log}(z_1z_2)=\mathrm{Log}(z_1)+\mathrm{Log}(z_2)-2m\pi i$$

O inteiro $m$ é o único elemento de $\{\ -1,0,1\ \}$ para o qual $\mathrm{Arg}(z_1)+\mathrm{Arg}(z_2)-2m\pi$ está em $(-\pi,\pi].$ A lei do produto não tem correção quando:

$$-\pi<\mathrm{Arg}(z_1)+\mathrm{Arg}(z_2)\leq\pi$$

Por exemplo, $\mathrm{Log}(-1)=i\pi$ e $(-1)(-1)=1.$ Os dois lados são:

$$
\begin{align}
\mathrm{Log}((-1)(-1))&=\mathrm{Log}(1)=0\\[6pt]
\mathrm{Log}(-1)+\mathrm{Log}(-1)&=2\pi i
\end{align}
$$

As duas expressões diferem por $2\pi i.$ A lei do quociente e a fórmula para o logaritmo principal de uma potência inteira têm termos de correção análogos em $2\pi i\mathbb{Z}.$ Antes de aplicar uma lei do logaritmo real a logaritmos complexos principais, é preciso verificar se os argumentos selecionados cruzam o corte de ramificação.

## Derivada e série de potências local

Todo ramo logarítmico em um domínio aberto é complexamente diferenciável. Fixe um ponto $z_0$ no domínio de $L.$ A derivada da exponencial em $L(z_0)$ é $e^{L(z_0)}=z_0\neq0.$ Pelo teorema da função inversa local, a exponencial é injetora em alguma vizinhança $V$ de $L(z_0),$ e sua inversa na imagem de $V$ é complexamente diferenciável. Como $L$ é contínua, uma vizinhança $W$ suficientemente pequena de $z_0$ está contida nessa imagem e tem $L(W)\subseteq V.$ Para cada $z\in W,$ tanto $L(z)$ quanto a inversa local estão em $V$ e têm exponencial $z,$ logo são iguais. Portanto, $L$ é complexamente diferenciável perto de todo ponto de seu domínio.

Derivando a identidade $e^{L(z)}=z$ com a regra da cadeia, temos:

$$
\begin{align}
e^{L(z)}L'(z)&=1\\[6pt]
zL'(z)&=1\\[6pt]
L'(z)&=\frac{1}{z}
\end{align}
$$

A derivada é independente do ramo porque dois ramos em um domínio conexo diferem por um múltiplo constante de $2\pi i.$

Perto de $z=1,$ o ramo principal tem uma série de potências. Para $|u|<1,$ a série geométrica para $1/(1+u)$ converge. Sua primitiva termo a termo com valor 0 em $u=0$ é $\mathrm{Log}(1+u):$

$$\mathrm{Log}(1+u)=\sum_{n=1}^{\infty}(-1)^{n+1}\frac{u^n}{n}=u-\frac{u^2}{2}+\frac{u^3}{3}-\frac{u^4}{4}+\cdots$$

A condição $|u|<1$ significa que $1+u$ está no disco aberto centrado em 1 com raio 1. Esse disco não contém a origem nem qualquer ponto do corte de ramificação, portanto a soma da série é $\mathrm{Log}(1+u)$ em todo o disco.

## Conexão com potências complexas

Uma vez fixado um ramo logarítmico $L$ em um domínio $U,$ a potência correspondente para $a\in\mathbb{C}$ e $z\in U$ é:

$$z^a:=e^{aL(z)}$$

Se $L$ é substituído pelo ramo $L+2k\pi i,$ o valor é multiplicado por $e^{2k\pi ia}.$ Quando $a$ é um inteiro, esse fator é 1, logo o valor é independente do ramo. Para um expoente complexo geral, a potência pode ter valores diferentes em ramos diferentes.

Para $i^i,$ todos os logaritmos de $i$ são:

$$\log i=\left\{\ i\left(\frac{\pi}{2}+2k\pi\right)\mid k\in\mathbb{Z}\ \right\}$$

Os valores correspondentes de $i^i$ são:

$$i^i=\left\{\ e^{-\pi/2-2k\pi}\mid k\in\mathbb{Z}\ \right\}$$

Todo valor nesse conjunto é um número real positivo. Para o logaritmo principal, $k=0,$ logo o valor principal de $i^i$ é $e^{-\pi/2}.$
