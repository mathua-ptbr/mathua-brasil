# Dinâmica do SIS e equilíbrios endêmicos

Em um modelo SIS, os indivíduos recuperados retornam imediatamente à classe dos suscetíveis, pois não há imunidade duradoura. A população pode se estabilizar em uma prevalência endêmica positiva sempre que a transmissão superar a recuperação. O nível endêmico é determinado pelo equilíbrio entre infecção e recuperação e se aproxima de uma forma logística à medida que a prevalência cresce.

## Hipóteses do modelo

Sejam $S(t)$ e $I(t)$ os indivíduos suscetíveis e infecciosos em uma população de tamanho constante $N=S+I$, ou seja $I(t)$ a contagem de infecciosos com $S=N-I$. A transmissão é $\beta SI/N$ e a recuperação devolve os indivíduos diretamente a $S$ à taxa $\gamma I$. Os parâmetros $\beta>0$ e $\gamma>0$ são constantes, a mistura é homogênea e não há imunidade nem demografia além do tamanho populacional fixo. Equivalentemente, $dI/dt=\beta I(1-I/N)-\gamma I$.

## Modelo SIS sem imunidade

A dinâmica do SIS é $dI/dt=\frac{\beta I(N-I)}{N}-\gamma I=\beta I(1-I/N)-\gamma I=(\beta-\gamma)I-\frac{\beta}{N}I^2$. Os suscetíveis satisfazem $S=N-I$. O espaço de estados é $I\in[0,N]$. Em $I=0$, o estado livre de doença tem taxa de crescimento linear $\beta-\gamma$, logo é estável se $\beta<\gamma$ e instável se $\beta>\gamma$. Em $I=N$, toda a população está infectada e $dI/dt=-\gamma N<0$, de modo que a população inteira não pode permanecer endêmica, pois a recuperação devolve continuamente indivíduos à suscetibilidade. O termo quadrático representa a saturação da transmissão à medida que os suscetíveis se tornam escassos.

## Dedução

### Equilíbrio endêmico

Igualando $dI/dt=0$ com $I>0$, obtém-se $\beta(1-I^*/N)=\gamma$, logo $I^*/N=1-\frac{\gamma}{\beta}=1-\frac{1}{R_0}$, em que $R_0=\beta/\gamma$. O equilíbrio endêmico existe como fração positiva quando $\beta>\gamma$. Em termos de contagens, $I^*=N(1-\gamma/\beta)$. Linearizando $f(I)=I[(\beta-\gamma)-\beta I/N]$, obtém-se $f'(0)=\beta-\gamma$ e $f'(I^*)=\beta-\gamma-2\beta I^*/N=-(\beta-\gamma)<0$, de modo que o equilíbrio endêmico é localmente estável quando existe. Assim, o modelo exibe uma bifurcação transcrítica em $\beta=\gamma$: para $\beta\le\gamma$ os únicos equilíbrios têm $I=0$ e, para $\beta>\gamma$, surge um equilíbrio positivo estável.

## Crescimento líquido fora do equilíbrio

Em uma contagem arbitrária de infecciosos $I$, a taxa instantânea é $dI/dt=(\beta-\gamma)I-\frac{\beta}{N}I^2$. A taxa per capita é $(1/I)dI/dt=\beta(1-I/N)-\gamma$, que decresce linearmente com a prevalência. Essa dependência negativa da densidade estabiliza o estado endêmico: acima de $I^*$ a recuperação supera a infecção e, abaixo de $I^*$, a infecção supera a recuperação. Em uma pequena perturbação $I=I^*+u$ com $|u|\ll N$, $du/dt\approx -(\beta-\gamma)u$, de modo que os desvios decaem à taxa $\beta-\gamma$. A mesma expressão mostra por que tratar $R_0$ como constante falha em prevalências altas: o número de reprodução efetivo é $R_0(1-I/N)$.

## Exemplo resolvido

Tome $N=1000$, $\beta=0,4$ por dia e $\gamma=0,1$ por dia. Então $R_0=\beta/\gamma=4$ e a fração endêmica é $1-1/4=0,75$, logo $I^*=750$ indivíduos infecciosos. Em $I=200$, a taxa é $dI/dt=(0,4-0,1)\cdot 200-(0,4/1000)\cdot 200^2=60-16=44$ indivíduos por dia, de modo que a prevalência cresce. Em $I=900$, a taxa é $0,3\cdot 900-0,0004\cdot 810000=270-324=-54$ indivíduos por dia, de modo que a prevalência decresce em direção a 750.

## Contraexemplo e limitações

O modelo SIS com mistura homogênea prevê uma aproximação suave à prevalência endêmica, mas infecções sexualmente transmissíveis ou hospitalares reais frequentemente apresentam oscilações devido a mudanças comportamentais ou sazonalidade. Ele também ignora a possibilidade de que a imunidade seja parcial ou temporária, o que exige um modelo SIRS. Quando $\beta\le\gamma$, não há equilíbrio endêmico positivo e a fórmula $1-\gamma/\beta$ é zero ou negativa; relatar uma prevalência negativa é inválido. Por fim, o modelo supõe uma população fechada, sem nascimentos e mortes, de modo que não consegue capturar a persistência endêmica por reposição demográfica de suscetíveis quando a recuperação é rápida.

### Erro comum

Os estudantes frequentemente confundem a prevalência endêmica do SIS com o tamanho final do SIR. No SIS, a doença persiste indefinidamente em $I^*/N=1-\gamma/\beta$, enquanto no SIR a classe dos infecciosos eventualmente tende a zero. Outro erro é usar $I^*=N(1-\beta/\gamma)$ e inverter a razão. Por fim, podem pensar que aumentar a taxa de recuperação sempre reduz linearmente a prevalência endêmica; isso ocorre até $\gamma=\beta$, ponto em que o equilíbrio desaparece com comportamento descontínuo da derivada no limiar.

## Conceitos relacionados

Esta aula se baseia no limiar de R0 e na dinâmica logística. Ela conduz aos modelos SEIR, ao SIR endêmico com demografia e à vacinação em infecções recorrentes.
