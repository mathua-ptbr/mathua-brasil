# Relação entre o pico epidêmico e o tamanho final

À medida que uma epidemia SIR segue seu curso, o número final de infectados satisfaz um balanço implícito entre o esgotamento dos suscetíveis e a transmissão. A relação liga a taxa de ataque final a $R_0$ sem resolver as equações dependentes do tempo. Uma integral da equação dos infectados também fornece a prevalência de pico como uma função fechada da fração inicial de suscetíveis e de $R_0$.

## Hipóteses do modelo

Use o modelo SIR $\dot S=-\beta SI/N$, $\dot I=\beta SI/N-\gamma I$ com $N$ constante e $R_0=\beta/\gamma$. Sejam $s=S/N$, $i=I/N$ e $z$ a fração final de infectados, supondo que se parte de $s(0)=s_0$ com fração inicial de infectados desprezível e $i(0)\approx 0$. A epidemia termina com $I\to 0$ e $S\to S_\infty$. As equações são tratadas no limite determinístico de mistura homogênea e não há dinâmica vital.

## Dedução

### Equação do tamanho final para o SIR

Divida $dS/dt$ por $dI/dt$ ou use $dI/dS$. De $dS/dt=-\beta S I/N$ e $dI/dt=\beta SI/N-\gamma I$ obtemos $\frac{dI}{dS}=\frac{\beta SI/N-\gamma I}{-\beta SI/N}=-1+\frac{\gamma N}{\beta S}=-1+\frac{1}{R_0 s}$. Integrando de $s_0$ a $s_\infty$ com $i(0)\approx 0$ e $i(\infty)=0$ resulta $0=s_0-s_\infty+\frac{1}{R_0}\ln\frac{s_\infty}{s_0}$. Alternativamente, $dS/dR=-\beta S/(\gamma N)=-R_0 S/N$ integra-se para $S_\infty=S_0 e^{-R_0 R_\infty/N}$. Com $R_\infty/N=s_0-s_\infty$, isso é $s_\infty=s_0e^{-R_0(s_0-s_\infty)}$. A fração final de infectados é $z=s_0-s_\infty$ e satisfaz $z=s_0(1-e^{-R_0 z})$.

## Integral da prevalência de pico

Integrando $dI/ds=-1+1/(R_0 s)$ de $s_0$ até um $s$ arbitrário obtém-se $i(s)=s_0-s+\frac{1}{R_0}\ln\frac{s}{s_0}$. O pico de $i$ ocorre onde $di/ds=0$, isto é, $s=1/R_0$, desde que a epidemia cresça inicialmente, de modo que $s_0>1/R_0$. Substituindo, obtém-se $i_{peak}=s_0-\frac{1}{R_0}-\frac{1}{R_0}\ln(R_0 s_0)$. Se $s_0=1$, isso se simplifica para $i_{peak}=1-\frac{1+\ln R_0}{R_0}$. O pico é positivo sempre que $R_0 s_0>1$, e o tamanho final supera o pico porque os indivíduos infectados continuam após o pico.

## Fração inicial de suscetíveis e taxa de ataque

Para $s_0=1$, a equação do tamanho final se reduz à clássica $z=1-e^{-R_0 z}$, que tem a raiz trivial $z=0$ e uma única raiz positiva quando $R_0>1$. Quando $s_0<1$, o limiar para uma epidemia positiva é $R_0 s_0>1$, de modo que uma população parcialmente imune pode impedir um surto mesmo se $R_0>1$. A taxa de ataque $z$ é a fração de toda a população infectada, enquanto $z/s_0$ é a fração do grupo inicialmente suscetível que foi infectada. Para $R_0$ grande, o tamanho final se aproxima de $s_0$, significando que quase todas as pessoas inicialmente suscetíveis são infectadas; para $R_0$ logo acima de $1/s_0$, o tamanho final é pequeno.

## Exemplo resolvido

Considere uma epidemia SIR com $R_0=2$ e $s_0=1$. A equação do tamanho final é $z=1-e^{-2z}$, cuja raiz positiva é aproximadamente $z\approx 0,797$, de modo que cerca de 79,7 por cento da população é infectada. A prevalência de pico é $i_{peak}=1-1/2-(1/2)\ln 2\approx 0,5-0,3466=0,1534$, ou 15,34 por cento da população. Se $s_0=0,6$, então $R_0 s_0=1,2>1$ e resolver $z=0,6(1-e^{-2z})$ dá $z\approx 0,1882$, que é 31,37 por cento do grupo inicialmente suscetível.

## Contraexemplo e limitações

A expressão fechada do pico supõe $i(0)\approx 0$ e ausência de dinâmica vital; com prevalência inicial pequena, a fórmula fica ligeiramente subestimada. A equação do tamanho final sempre tem a raiz trivial $z=0$; resolver numericamente exige selecionar a raiz positiva quando $R_0s_0>1$ e reportar zero quando $R_0s_0\le 1$. Em um surto estocástico próximo do limiar, o tamanho final determinístico pode superestimar o tamanho médio do surto porque algumas cadeias se extinguem precocemente. A mistura heterogênea altera a relação do tamanho final e tipicamente a reduz em relação à fórmula homogênea.

### Erro comum

Os estudantes frequentemente substituem $z=0$ na equação do tamanho final, veem que ela satisfaz a equação e relatam ausência de epidemia mesmo quando $R_0>1$. A solução correta é a maior raiz positiva. Outro erro é usar $R_0$ em vez de $R_0 s_0$ como limiar quando a população é parcialmente suscetível. Por fim, confundem a prevalência de pico com o tamanho final; a fração final de infectados é maior porque as infecções continuam após o pico.

## Conceitos relacionados

Esta aula se baseia no modelo SIR e no limiar de R0. Ela se conecta à imunidade coletiva, à previsão de epidemias e ao impacto da vacinação.
