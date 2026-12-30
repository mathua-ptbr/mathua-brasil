# Modelo epidêmico SIR de Kermack-McKendrick

O modelo SIR divide uma população fechada em classes de suscetíveis, infecciosos e recuperados. A infecção move os indivíduos de suscetível para infeccioso a uma taxa proporcional aos contatos entre as duas classes, e a recuperação os move para uma classe imune permanente. O modelo explica o comportamento de limiar epidêmico, o pico de um surto e por que uma epidemia pode terminar antes que todos estejam infectados.

## Hipóteses do modelo

Sejam $S(t)$, $I(t)$ e $R(t)$ números não negativos de indivíduos suscetíveis, infecciosos e recuperados em uma população fechada de tamanho constante $N=S+I+R$. Os parâmetros são o coeficiente de transmissão $\beta>0$ e a taxa de recuperação $\gamma>0$. As equações são $\dot S=-\beta SI/N$, $\dot I=\beta SI/N-\gamma I$ e $\dot R=\gamma I$. Os contatos são homogêneos, a recuperação é exponencial com média $1/\gamma$, e a infecção confere imunidade permanente. Não ocorrem nascimentos, mortes, latência nem perda de imunidade.

## Dedução

### Equações SIR de Kermack-McKendrick

O sistema SIR é $\frac{dS}{dt}=-\frac{\beta SI}{N}$, $\frac{dI}{dt}=\frac{\beta SI}{N}-\gamma I$ e $\frac{dR}{dt}=\gamma I$. O termo de incidência de ação de massa $\beta SI/N$ conta as novas infecções por unidade de tempo: cada indivíduo infeccioso faz $\beta/N$ contatos efetivos por unidade de tempo e uma fração $S/N$ deles é com suscetíveis. Somando as três equações, obtém-se $\frac{d}{dt}(S+I+R)=0$, logo $N$ se conserva. A equação dos recuperados fica desacoplada uma vez conhecido $I$, pois $R(t)=N-S(t)-I(t)$. O espaço de estados é o simplex $S,I,R\ge 0$ com $S+I+R=N$.

## Incidência, recuperação e balanço dos infecciosos

A classe dos infecciosos ganha $\beta SI/N$ a cada unidade de tempo e perde $\gamma I$. Assim, $dI/dt=I(\beta S/N-\gamma)$. Quando $\beta S/N>\gamma$, as infecções crescem; quando $\beta S/N<\gamma$, elas diminuem. O fluxo de saída por recuperação é $\gamma I$, e nos instantes iniciais, quando quase todos os indivíduos são suscetíveis, o risco de recuperação per capita é constante e igual a $\gamma$. Se $I=0$, então $dI/dt=0$ e nenhuma epidemia pode começar a partir de uma população puramente suscetível e recuperada. O número total de indivíduos que já foram infectados é $R(\infty)$, não necessariamente $N$, pois podem restar suscetíveis depois que a transmissão cessa.

## Pico epidêmico e suscetibilidade de limiar

No pico da curva dos infecciosos, $dI/dt=0$ com $I>0$, logo $\beta S/N=\gamma$ e a fração de suscetíveis é $S/N=\gamma/\beta=1/R_0$, em que $R_0=\beta/\gamma$. Antes do pico, $S/N>1/R_0$ e $I$ cresce; depois do pico, o esgotamento dos suscetíveis reduz $S/N$ abaixo do limiar e $I$ decresce. Mesmo sem dinâmica vital, a epidemia termina com $S(\infty)>0$, pois a transmissão se torna subcrítica antes que os suscetíveis se esgotem. A condição $R_0>1$ é necessária para um surto inicialmente crescente.

## Exemplo resolvido

Tome $N=1000$, $S=800$, $I=50$, $R=150$, $\beta=0.6$ por dia e $\gamma=0.2$ por dia. A incidência diária é $\beta SI/N=0.6\cdot 800\cdot 50/1000=24$ novas infecções por dia e a recuperação é $\gamma I=0.2\cdot 50=10$ indivíduos por dia, logo $dI/dt=24-10=14$ indivíduos infecciosos por dia. O pico ocorre quando $S/N=\gamma/\beta=0.2/0.6=1/3$, então restam $S=333.33$ suscetíveis no pico. O número básico de reprodução é $R_0=\beta/\gamma=0.6/0.2=3$.

## Contraexemplo e limitações

O modelo SIR básico supõe mistura homogênea; em uma rede de contatos, um único superespalhador bem conectado pode causar um surto mesmo quando a estimativa de campo médio é subcrítica. Ele também supõe períodos infecciosos com distribuição exponencial. Se o período infeccioso for quase fixo, a epidemia pode se comportar de modo diferente, e o limiar simples $R_0>1$ ainda governa o crescimento inicial, mas a forma muda. O modelo ignora nascimentos e mortes, então se aplica a um único surto em um curto intervalo de tempo. Por fim, a condição de pico $S/N=1/R_0$ exige $I>0$; se nenhum indivíduo infeccioso estiver presente, a classe dos infecciosos permanece nula para todo o tempo.

### Erro comum

Os estudantes frequentemente impõem $S/N=1/R_0$ no fim da epidemia; essa condição descreve o pico de $I$, não o fim. Outro erro é usar a população total $N$ em vez da fração atual de suscetíveis na taxa de incidência, ou esquecer que $\beta$ tem unidades de tempo inverso apenas quando multiplicado por $I$. Por fim, podem pensar que todos os $N$ indivíduos acabam se infectando, mas no SIR uma epidemia termina com $S(\infty)$ positivo, a menos que $R_0\to\infty$ ou que a infectividade seja modificada.

## Conceitos relacionados

Esta aula se apoia em cinética de ação de massa e em sistemas dinâmicos bidimensionais. Ela fundamenta $R_0$, relações de tamanho final, limiares de vacinação e extensões SEIR.
