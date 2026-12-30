# Transformada discreta de Fourier e convolução circular

A transformada discreta de Fourier amostra a DTFT de uma sequência finita em frequências igualmente espaçadas e é o núcleo computacional da análise espectral. É uma bijeção linear sobre sequências de comprimento $N$, de modo que a multiplicação no domínio da frequência corresponde à convolução circular, e não à convolução linear comum. Compreender o efeito de enrolamento (wraparound) e o preenchimento com zeros é essencial para implementações corretas de filtros.

## Definição

A transformada discreta de Fourier de $N$ pontos de uma sequência de comprimento $N$ $x[0],\dots,x[N-1]$ é $X[k]=\sum_{n=0}^{N-1}x[n]e^{-j2\pi kn/N}$ para $k=0,\dots,N-1$. A inversa é $x[n]=\frac{1}{N}\sum_{k=0}^{N-1}X[k]e^{j2\pi kn/N}$. A convolução circular de comprimento $N$ de $x$ e $h$ é $y[n]=\sum_{m=0}^{N-1}x[m]h[(n-m)\bmod N]$, e sua DFT é o produto $X[k]H[k]$. A convolução linear de comprimentos $N_1$ e $N_2$ coincide com a convolução circular de comprimento $N$ quando $N\ge N_1+N_2-1$ com preenchimento com zeros.

## Bin DC e soma das amostras

Em $k=0$, todo fator de rotação $e^{-j2\pi 0 n/N}$ é igual a um, logo $X[0]=\sum_{n=0}^{N-1}x[n]$ é a soma de todas as amostras. Para uma sequência afim $x[n]=A+Bn$ em $0\le n\le N-1$, essa soma é $NA+B\,N(N-1)/2$. O bin de frequência zero mede, portanto, a componente média ou DC multiplicada pelo comprimento do registro.

## Transformadas de dois coeficientes e magnitude dos bins

Para uma sequência de quatro pontos com apenas $x[0]=A$ e $x[1]=B$ não nulos, o bin $k=1$ é $X[1]=A+Be^{-j2\pi/4}=A-jB$. Sua magnitude é $\sqrt{A^2+B^2}$. De modo mais geral, cada bin sonda uma projeção complexa das amostras sobre um par de vetores de base senoidais ortogonais; as fases das raízes da unidade dependem tanto de $k$ quanto de $N$.

## Convolução circular e enrolamento

A convolução circular dobra os índices módulo $N$. Para duas sequências de comprimento dois $x=[a,b]$ e $h=[c,d]$ com $N=2$, a primeira saída é $y[0]=x[0]h[0]+x[1]h[1]=ac+bd$, pois o índice $-1$ dá a volta para 1. A convolução linear começaria apenas com $ac$ e colocaria $bd$ no índice dois. O preenchimento com zeros até o comprimento três separa o termo enrolado e recupera a convolução linear.

## Dedução

Os vetores de base da DFT satisfazem a relação de ortogonalidade $\sum_{n=0}^{N-1}e^{j2\pi (k-m)n/N}=N$ quando $k\equiv m\pmod N$ e zero caso contrário. Substituindo a transformada direta na soma inversa e usando a ortogonalidade, obtém-se $x[n]$. Para a convolução circular, escreva a DFT de $y[n]=\sum_m x[m]h[(n-m)\bmod N]$ e troque as somas; a mudança de índice produz o produto $X[k]H[k]$. O enrolamento ocorre porque a aritmética dos índices é módulo $N$.

## Exemplo resolvido

Para uma sequência de $N=5$ $x[n]=3+2n$ em $0\le n\le4$, o bin DC é $X[0]=5\times3+2\times(5\times4/2)=15+20=35$. Para uma sequência de quatro pontos $x[0]=3$, $x[1]=4$ e o restante zero, $|X[1]|=|3-j4|=\sqrt{25}=5,00$. Para as sequências de comprimento dois $x=[2,1]$ e $h=[3,-4]$ convoluídas circularmente em $N=2$, $y[0]=2\times3+1\times(-4)=2$.

## Contraexemplo

A convolução linear de comprimento dois de $x=[2,1]$ e $h=[3,-4]$ é $y_{\mathrm{lin}}=[6,-5,-4]$. Sua convolução circular de comprimento dois é $y_{\mathrm{circ}}=[2,-5]$, pois o último termo $-4$ dá a volta para o índice zero. Usar um produto de DFT de dois pontos para calcular a saída linear retornaria, portanto, 6 apenas para a primeira amostra se o enrolamento fosse ignorado; a primeira amostra circular real é 2.

### Erro comum

Os erros mais comuns são esquecer a normalização $1/N$ na transformada inversa, confundir convolução circular com convolução linear e aplicar um produto de DFT de $N$ pontos quando $N$ é menor que $N_1+N_2-1$. Outra armadilha é calcular um bin com o sinal errado do expoente ou omitir o fator $N$ na identidade de Parseval.

## Conceitos relacionados

Esta aula se apoia em Transformada de Fourier de tempo discreto e periodicidade espectral e em Multiplicação de matrizes. Ela prepara para a complexidade da transformada rápida de Fourier de Cooley-Tukey, para a conservação de energia de Parseval e Plancherel e para Janelamento finito e vazamento espectral.
