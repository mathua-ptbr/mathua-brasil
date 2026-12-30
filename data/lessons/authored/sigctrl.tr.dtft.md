# Transformada de Fourier de tempo discreto e periodicidade espectral

A transformada de Fourier de tempo discreto calcula o valor de uma sequência sobre a circunferência unitária e produz um espectro contínuo em frequência e periódico com período $2\pi$. A periodicidade é a assinatura espectral da amostragem no tempo. Sequências finitas, sequências geométricas e impulsos atrasados fornecem os blocos de construção básicos para os cálculos da DTFT.

## Definição

Para uma sequência absolutamente somável $x[n]$, a transformada de Fourier de tempo discreto é $X(e^{j\Omega})=\sum_{n=-\infty}^{\infty}x[n]e^{-j\Omega n}$, com frequência angular normalizada $\Omega$ em radianos por amostra. Como $e^{-j(\Omega+2\pi)n}=e^{-j\Omega n}$ para todo inteiro $n$, a transformada satisfaz $X(e^{j(\Omega+2\pi)})=X(e^{j\Omega})$. A transformada inversa integra ao longo de um período, $x[n]=\frac{1}{2\pi}\int_{-\pi}^{\pi}X(e^{j\Omega})e^{j\Omega n}\,d\Omega$.

## Periodicidade e sequências finitas

Uma sequência finita com suporte em $0\le n\le L-1$ tem DTFT $X(e^{j\Omega})=\sum_{n=0}^{L-1}x[n]e^{-j\Omega n}$. Em $\Omega=0$, todo fator exponencial é igual a um, logo $X(e^{j0})$ é a soma das amostras. Se a sequência for igual a uma constante $A$ nesse intervalo, a soma é $AL$. Calcular em uma frequência equivalente, como $5\pi/2$, primeiro reduz o ângulo módulo $2\pi$ para $\pi/2$.

## Sequências geométricas na circunferência unitária

A sequência geométrica causal $x[n]=Ar^nu[n]$ com $|r|<1$ tem transformada $X(e^{j\Omega})=A/(1-re^{-j\Omega})$. Em $\Omega=\pi$, o fator $e^{-j\pi n}=(-1)^n$, então a série se torna a soma geométrica alternada $A/(1+r)$. O módulo em $\Omega=\pi$ é, portanto, menor que o valor em corrente contínua $A/(1-r)$.

## Fase de atraso e superposição em quadratura

Um atraso de uma amostra multiplica a DTFT por $e^{-j\Omega}$. Para $x[n]=A\delta[n-1]+B\delta[n-2]$, a transformada é $Ae^{-j\Omega}+Be^{-j2\Omega}$. Em $\Omega=\pi/2$, os termos se tornam $-jA-B$, cujo módulo é $\sqrt{A^2+B^2}$. Os atrasos alteram a fase e combinam as amostras em quadratura sem alterar a escala de módulo de cada amostra.

## Dedução

A periodicidade decorre diretamente ao substituir $\Omega+2\pi$ na soma que define a transformada e usar $e^{-j2\pi n}=1$ para $n$ inteiro. Para a sequência geométrica, fatore a soma como $\sum_{n=0}^{\infty}A(re^{-j\Omega})^n$; a convergência exige $|re^{-j\Omega}|=|r|<1$, e a fórmula da série geométrica fornece $A/(1-re^{-j\Omega})$. Substituindo $\Omega=\pi$, obtém-se $e^{-j\pi}=-1$ e o denominador $1+r$. Substituindo $\Omega=\pi/2$ na soma dos dois impulsos, obtém-se $e^{-j\pi/2}=-j$ e $e^{-j\pi}=-1$.

## Exemplo resolvido

Para uma sequência igual a 4 em $0\le n\le5$ e zero fora desse intervalo, $X(e^{j0})=4\times6=24$. Para $x[n]=8(0.6)^nu[n]$, o valor da DTFT em $\Omega=\pi$ é $8/(1+0.6)=5.00$. Para $x[n]=3\delta[n-1]+4\delta[n-2]$, a redução periódica leva $5\pi/2$ a $\pi/2$, então $X=-4-3j$ e $|X|=\sqrt{16+9}=5.00$.

## Contraexemplo

O degrau unitário $x[n]=u[n]$ não é absolutamente somável, então a fórmula geométrica $1/(1-e^{-j\Omega})$ não é uma DTFT finita comum: em $\Omega=0$, a série diverge e sua transformada no sentido das distribuições contém um trem de impulsos periódico. Tratar a fórmula como um espectro contínuo em $\Omega=0$ ignora a massa infinita em corrente contínua.

### Erro comum

Um erro muito comum é tratar a DTFT como aperiódica e calcular um novo valor em $5\pi/2$ do zero, em vez de reduzir módulo $2\pi$. Outro erro é aplicar diretamente a escala de frequência do tempo contínuo: no tempo discreto, a variável independente é o ângulo normalizado $\Omega$, e a frequência $f$ entra como $\Omega=2\pi f/f_s$. Lembre-se também de que $|X(e^{j\Omega})|$ é periódico mesmo quando a sequência não é simétrica.

## Conceitos relacionados

Esta aula se baseia em Transformada de Fourier de tempo contínuo e dualidade. Ela prepara Transformada de Fourier discreta e convolução circular, Transformada Z e regiões de convergência discretas e Transformada de Fourier de tempo curto e resolução tempo-frequência.
