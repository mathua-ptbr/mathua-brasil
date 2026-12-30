# Autocorrelação e densidade espectral de potência de Wiener-Khinchin

Para um processo aleatório estacionário no sentido amplo, a autocorrelação depende apenas do atraso temporal e o teorema de Wiener-Khinchin identifica sua transformada de Fourier como a densidade espectral de potência. A DEP descreve como a potência média quadrática se distribui em frequência, e sua integral sobre todas as frequências é igual à autocorrelação no atraso zero. Ruído branco e senoides de fase aleatória são modelos estacionários padrão com espectros simples.

## Definição

Um processo real $x(t)$ é estacionário no sentido amplo quando sua média é constante e sua autocorrelação $R(\tau)=\mathbb{E}[x(t+\tau)x(t)]$ depende apenas do atraso $\tau$. O teorema de Wiener-Khinchin afirma que a densidade espectral de potência é $S(\omega)=\int_{-\infty}^{\infty}R(\tau)e^{-j\omega\tau}\,d\tau$ para uma autocorrelação absolutamente integrável, com inversa $R(\tau)=\frac{1}{2\pi}\int_{-\infty}^{\infty}S(\omega)e^{j\omega\tau}\,d\omega$. A potência média quadrática total é $R(0)=\frac{1}{2\pi}\int S(\omega)\,d\omega$. Para uma senoide de fase aleatória $A\cos(\omega_0t+\Theta)$ com $\Theta$ uniforme em $[0,2\pi)$, a autocorrelação é $\frac{A^2}{2}\cos(\omega_0\tau)$.

## Autocorrelação exponencial e DEP

Para $R(\tau)=Ae^{-a|\tau|}$ com $A>0$ e $a>0$, o módulo ao quadrado é par e a integral de Fourier fornece $S(\omega)=\frac{2Aa}{a^2+\omega^2}$. Na frequência zero a DEP é igual a $2A/a$, enquanto $R(0)=A$ é a potência total obtida integrando o espectro lorentziano sobre todas as frequências. Uma taxa de decaimento $a$ maior alarga o espectro mantendo a potência total fixa.

## DEP plana e potência limitada em banda

O ruído branco ideal tem DEP bilateral constante $S(f)=N_0/2$ sobre todas as frequências. Ao passá-lo por um filtro passa-faixa ideal cobrindo $[-B,B]$, obtém-se a potência $P=\int_{-B}^{B}(N_0/2)\,df=N_0B$. A densidade bilateral divide o peso total pela metade, e o comprimento do intervalo simétrico $2B$ cancela essa metade. A potência total sobre todas as frequências seria infinita, portanto o ruído branco físico é sempre limitado em banda.

## Autocorrelação de senoide de fase aleatória

Uma senoide com fase aleatória uniformemente distribuída tem média zero e autocorrelação $R(\tau)=\frac{A^2}{2}\cos(\omega_0\tau)$. Seu valor no atraso zero é $A^2/2$, coincidindo com a potência média calculada em um período. Duas senoides independentes de fase aleatória em frequências distintas somam suas autocorrelações, de modo que sua potência média quadrática total é a soma $(A^2+B^2)/2$.

## Dedução

Substitua a definição de autocorrelação na transformada de Fourier e faça a média sobre a fase aleatória ou a esperança. Para a exponencial, divida a integral em zero e calcule duas exponenciais decrescentes para obter a lorentziana. Para a senoide aleatória, escreva o produto em termos de ângulos de soma e diferença e faça a média sobre a fase uniforme; o termo no dobro da frequência da portadora tem média zero, restando $\frac{A^2}{2}\cos(\omega_0\tau)$. A independência das duas senoides elimina os termos cruzados em frequências distintas.

## Exemplo resolvido

Para $R(\tau)=6e^{-3|\tau|}$, a DEP na frequência zero é $S(0)=2\times6/3=4,00$. Ruído branco com DEP bilateral $N_0/2$ em que $N_0=20$ mV$^2$/Hz passado por $[-50,50]$ Hz tem potência $N_0B=20\times50=1000$ mV$^2$. Duas senoides independentes de fase aleatória com amplitudes 3 e 4 têm potência total $(3^2+4^2)/2=12,5$.

## Contraexemplo

Se alguém esquecer o fator bilateral na transformada da autocorrelação exponencial, pode escrever $S(\omega)=Aa/(a^2+\omega^2)$ em vez de $2Aa/(a^2+\omega^2)$. Integrar esse candidato sobre todas as frequências fornece metade da potência total conhecida $R(0)=A$, violando a exigência de que a DEP integre à autocorrelação no atraso zero. O fator dois ausente vem de integrar tanto os atrasos positivos quanto os negativos.

### Erro comum

Os principais erros são misturar as convenções de DEP unilateral e bilateral, esquecer o fator dois em $2A/a$ e usar a amplitude em vez da amplitude ao quadrado sobre dois para uma senoide de fase aleatória. Outro erro é supor que todo sinal determinístico tem uma DEP convencional; sinais periódicos ou de potência finita exigem impulsos ou espectros limites em vez de funções integráveis ordinárias.

## Conceitos relacionados

Esta aula se apoia em Transformada de Fourier em tempo contínuo e dualidade e Processos aleatórios estacionários. Ela prepara para Filtragem de Wiener ótima para sinais ruidosos e filtragem de Kalman-Bucy, LQG e robustez H-infinito.
