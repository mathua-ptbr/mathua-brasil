# Transformada de Fourier de distribuições temperadas

A transformada de Fourier é um isomorfismo contínuo do espaço de Schwartz e se estende por dualidade a um isomorfismo de distribuições temperadas. As derivadas tornam-se multiplicação pelas variáveis de frequência, a convolução de deltas torna-se adição de localizações e a multiplicação por x torna-se derivação em frequência.

## Definição e propriedades básicas no espaço de Schwartz

Para $\varphi\in\mathcal{S}(\mathbb{R}^n)$ a transformada de Fourier é $\widehat{\varphi}(\xi)=\int_{\mathbb{R}^n}\varphi(x)e^{-ix\cdot\xi}\,dx$ e a inversa é $\varphi(x)=(2\pi)^{-n}\int\widehat{\varphi}(\xi)e^{ix\cdot\xi}\,d\xi$. A transformada de Fourier aplica $\mathcal{S}$ isomorficamente sobre $\mathcal{S}$, com $\|\widehat{\varphi}\|_{L^2}=(2\pi)^{n/2}\|\varphi\|_{L^2}$ sob esta normalização. Para uma distribuição temperada $T$ defina $\widehat{T}(\varphi)=T(\widehat{\varphi})$ para toda função teste de Schwartz $\varphi$; isto é novamente uma distribuição temperada porque $\varphi\mapsto\widehat{\varphi}$ é um automorfismo contínuo de $\mathcal{S}$. A transformada de Fourier em $\mathcal{S}'$ estende a transformada de Fourier clássica em $L^1$ e é um isomorfismo cuja inversa é obtida substituindo $i$ por $-i$ e incluindo o fator $(2\pi)^{-n}$. Em particular $\widehat{\delta_a}(\xi)=e^{-ia\xi}$ e $\widehat{\delta_a^{(k)}}=(i\xi)^k e^{-ia\xi}$ em uma dimensão, de modo que o módulo da transformada de Fourier de $c\delta^{(k)}$ na frequência $\xi=a$ é $|c|a^k$ para $a>0$. Com $c=2$, $k=2$ e $a=3$ o módulo é $2\cdot9=18$; com as escolhas de parâmetros da família de prática o mesmo produto é $c a^k$.

## Teorema

A transformada de Fourier converte derivação em multiplicação: $\widehat{T'}(\xi)=i\xi\widehat{T}(\xi)$ para uma distribuição temperada unidimensional.

## Derivadas, convolução e deslocamentos de delta

### Esboço da demonstração

**Esboço da demonstração:** para funções de Schwartz integre por partes, $\langle T',\varphi\rangle=-\langle T,\varphi'\rangle$ e $\widehat{\varphi'}(\xi)=i\xi\widehat{\varphi}(\xi)$, então a dualidade fornece a identidade. A convolução com uma distribuição delta desloca uma distribuição: $T*\delta_a(\varphi)=T(\varphi(\cdot-a))$ e $\delta_a*\delta_b=\delta_{a+b}$, porque a transformada de Fourier multiplica como $e^{-ia\xi}e^{-ib\xi}=e^{-i(a+b)\xi}$.

## Exemplo resolvido

Para $a=-2$ e $b=-8$ a convolução é $\delta_{-10}$, localizada em $-10$. Em geral a convolução de duas distribuições temperadas nem sempre está definida; por exemplo, a convolução de duas funções constantes diverge. Uma condição suficiente é que uma das distribuições tenha suporte compacto, o que cobre todas as combinações finitas de deltas e suas derivadas.

## Multiplicação por x e derivação em frequência

A multiplicação pela coordenada $x$ corresponde, sob a transformada de Fourier, à derivação em frequência: $\widehat{xT}(\xi)=i\frac{d}{d\xi}\widehat{T}(\xi)$ em uma dimensão. Partindo de $\widehat{\delta''}(\xi)=(i\xi)^2=-\xi^2$, obtemos $\widehat{x\delta''}(\xi)=i\frac{d}{d\xi}(-\xi^2)=-2i\xi$, cujo módulo em $\xi=9$ é 18. Incluindo um escalar $c=2$ multiplica o módulo por 2, resultando em 36. Diretamente no espaço de distribuições, $x\delta''=-2\delta'$ porque $\langle x\delta'',\varphi\rangle=\langle\delta'',x\varphi\rangle=(x\varphi)''(0)=2\varphi'(0)=-2\langle\delta',\varphi\rangle$, o que confere com o cálculo de Fourier. O emparelhamento de $T$ com $\varphi$ e a identidade de derivação em frequência valem para toda distribuição temperada; não é exigida nenhuma suavidade de $T$ como função.

## Contraexemplo

Seja $f=\mathbf{1}_{[-1,1]}$ a função indicadora do intervalo $[-1,1]$ em $\mathbb{R}$. Então $f\in L^1(\mathbb{R})\subseteq\mathcal{S}'(\mathbb{R})$ e sua transformada de Fourier é $\widehat f(\xi)=2\sin\xi/\xi$ com o valor 2 em 0. A função $\sin\xi/\xi$ não está em $L^1(\mathbb{R})$ porque $\int_1^\infty|\sin\xi|/\xi\,d\xi=\infty$. Assim, a transformada de Fourier não aplica $L^1$ em $L^1$; ela aplica o espaço maior das distribuições temperadas nele mesmo, e apenas funções integráveis especiais têm transformadas de Fourier integráveis.

### Erro comum

Supor que toda distribuição temperada tem uma transformada de Fourier pontual dada por uma função ordinária, ou esquecer a convenção do $2\pi$ e os sinais das derivadas. Lembre-se também de que a convolução de duas distribuições temperadas arbitrárias não precisa existir; as identidades com deltas são válidas porque massas pontuais têm suporte compacto.

## Conceitos relacionados

Esta aula se baseia em Distribuições temperadas e Análise de Fourier no espaço de Schwartz. Ela prepara os espaços de Sobolev, os multiplicadores de Fourier e a teoria das equações diferenciais parciais.
