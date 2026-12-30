# Operadores não limitados

Operadores não limitados surgem como operadores diferenciais, multiplicação por funções que crescem e geradores de semigrupos. Eles são definidos apenas em um domínio denso, e as questões centrais são a fechabilidade, as normas de gráfico, os adjuntos e as extensões autoadjuntas.

## Operadores fechados e normas de gráfico

Sejam $H,K$ espaços de Hilbert e seja $T:\operatorname{dom}T\subseteq H\to K$ um operador linear com domínio denso. O gráfico de $T$ é $\Gamma(T)=\{(x,Tx):x\in\operatorname{dom}T\}\subseteq H\oplus K$ com norma $\|(x,y)\|=(\|x\|^2+\|y\|^2)^{1/2}$. Então $T$ é **fechado** quando $\Gamma(T)$ é um subespaço fechado de $H\oplus K$; equivalentemente, sempre que $x_n\in\operatorname{dom}T$ satisfaz $x_n\to x$ e $Tx_n\to y$, tem-se $x\in\operatorname{dom}T$ e $Tx=y$. A norma de gráfico em $\operatorname{dom}T$ é $\|x\|_G=(\|x\|^2+\|Tx\|^2)^{1/2}$; ela faz de $\operatorname{dom}T$ um espaço de Hilbert exatamente quando $T$ é fechado. Se $\|x\|=sp$ e $\|Tx\|=sq$ onde $s=5$ e $(p,q)=(12,35)$ é um par pitagórico com hipotenusa 37, a norma de gráfico é $5\cdot37=185$. A norma de gráfico é estritamente mais forte que a norma original sempre que $T$ é não limitado, e um operador limitado em todo o $H$ é automaticamente fechado porque seu gráfico é a imagem contínua de $H$.

## Operadores de multiplicação e não limitação

Seja $(\Omega,\mu)$ um espaço de medida e seja $f:\Omega\to\mathbb{C}$ mensurável.

## Teorema

O operador de multiplicação $M_f$ em $L^2(\Omega,\mu)$ tem domínio $\operatorname{dom}M_f=\{g\in L^2:fg\in L^2\}$, que é sempre denso.

### Esboço da prova

Os conjuntos onde $|f|\le N$ crescem para $\Omega$, então as funções truncadas $g\mathbf{1}_{|f|\le N}$ estão no domínio e convergem para $g$ em $L^2$.

O operador $M_f$ é fechado, é limitado se e somente se $f\in L^\infty$, e então $\|M_f\|=\|f\|_\infty$. Ele é autoadjunto se e somente se $f$ é real quase em toda parte.

## Exemplo resolvido

Para o operador de multiplicação por $f(t)=a t$ em $L^2(0,b)$ com $a=4$ e $b=9$, o supremo essencial de $|f|$ é $a b=36$, então a norma do operador de multiplicação limitado é 36; em $L^2(\mathbb{R})$ a multiplicação por $t$ é não limitada porque seu supremo essencial é infinito. Seu espectro é a imagem essencial de $f$, e $M_f$ tem um autovalor $\lambda$ apenas quando o conjunto de nível $\{f=\lambda\}$ tem medida positiva.

## Adjuntos, índices de deficiência e extensões

Para um operador densamente definido $T$, seu adjunto tem domínio $\operatorname{dom}T^*=\{y\in K:\exists z\in H\text{ com }\langle Tx,y\rangle=\langle x,z\rangle\ \forall x\in\operatorname{dom}T\}$ e $T^*y=z$. Então $T\subseteq T^*$ se e somente se $T$ é simétrico. Um operador simétrico fechado tem índices de deficiência $m=\dim\ker(T^*-iI)$ e $n=\dim\ker(T^*+iI)$ e admite uma extensão autoadjunta se e somente se $m=n$; ele é autoadjunto se e somente se $m=n=0$. O operador minimal $d^n/dx^n$ em um intervalo com domínio $C_c^\infty$ tem índices de deficiência $(n,n)$, então sua soma de deficiência é $2n$. Uma soma direta de $k=10$ cópias com $n=4$ tem soma de deficiência $2\cdot10\cdot4=80$. Escolher um domínio autoadjunto equivale a escolher condições de contorno; a expressão diferencial sozinha não determina um operador autoadjunto.

## Contraexemplo

Seja $H=\ell^2$ com domínio $D$ igual às combinações lineares finitas dos vetores da base padrão, que é denso em $\ell^2$. Defina $T(\sum_{k=1}^N a_k e_k)=(\sum_{k=1}^N a_k)e_1$. Então $T$ é não limitado: o vetor unitário $x_N=N^{-1/2}\sum_{k=1}^N e_k$ tem $\|Tx_N\|=\sqrt N\to\infty$. Além disso, $T$ não é fechável: os vetores $y_N=N^{-1}\sum_{k=1}^N e_k$ satisfazem $\|y_N\|^2=1/N\to0$ e $\|Ty_N-e_1\|=0$, então o fecho do gráfico conteria tanto $(0,0)$ quanto $(0,e_1)$. Portanto, nem todo operador densamente definido tem um fecho ou um domínio adjunto denso.

### Erro comum

Tratar um operador não limitado como se estivesse definido e limitado em todo o espaço de Hilbert, ou esquecer o domínio ao escrever adjuntos e produtos. Um operador não limitado é um par $(T,\operatorname{dom}T)$; mudar o domínio pode alterar a simetria, a fechabilidade e a autoadjunção.

## Conceitos relacionados

Esta aula se baseia em Operadores adjuntos, Operadores simétricos e condições de domínio e geometria de espaços de Hilbert. Ela prepara o teorema de Stone, o teorema espectral para operadores autoadjuntos não limitados e semigrupos fortemente contínuos.
