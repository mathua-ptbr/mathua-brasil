# Filtragem de Kalman-Bucy, LQG e robustez H-infinito

A filtragem de Kalman-Bucy fornece o estimador de estado linear ótimo para um sistema linear de tempo contínuo excitado por ruído branco gaussiano. Combinando-a com o LQR por meio do princípio da separação, obtém-se o controle LQG, que minimiza o custo quadrático esperado para o modelo nominal. O controle H-infinito, por sua vez, minimiza o ganho no pior caso das perturbações para as saídas de desempenho e fornece um limitante direto de robustez contra incertezas de modelo.

## Definição

Um sistema linear gaussiano de tempo contínuo é $\dot{x}=Ax+Bw$, $y=Cx+v$, com ruído de processo $w$ e ruído de medição $v$ independentes, de média zero e brancos, com intensidades $Q$ e $R>0$. O filtro de Kalman-Bucy tem a forma $\dot{\hat{x}}=A\hat{x}+Bu+K_f(y-C\hat{x})$, com ganho de Kalman $K_f=PC^TR^{-1}$, em que a covariância do erro $P=P^T\ge0$ resolve a equação de Riccati $AP+PA^T-PC^TR^{-1}CP+Q=0$. Para a planta escalar estável $A=-a$, $C=c$, isso se torna $-2aP-(c^2/r)P^2+q=0$, com solução positiva $P=\frac{r}{c^2}(-a+\sqrt{a^2+c^2q/r})$. A equação de Riccati do LQR contínuo é $A^TP+PA-PBR^{-1}B^TP+Q=0$, com lei de controle $u=-R^{-1}B^TPx$ (ou ganho escalonado), dando a solução escalar $P=\frac{r}{b^2}(-a+\sqrt{a^2+b^2q/r})$. O LQG combina a realimentação de estados do LQR com um observador de Kalman-Bucy por meio do princípio da separação. A norma H-infinito de uma matriz de transferência estável $T$ é $\|T\|_\infty=\sup_{\omega}\sigma_{\max}(T(j\omega))$; o teorema do pequeno ganho garante estabilidade robusta quando a norma da incerteza satisfaz $\|\Delta\|_\infty<1/\|T\|_\infty$ e, para um pico de sensibilidade $M_s$, o limitante admissível de incerteza multiplicativa é $1/M_s$.

## Solução escalar do LQR e de Riccati

Para $A=-a$, entrada $B=b$, peso de estado $q>0$ e peso de controle $r>0$, a equação algébrica de Riccati escalar é $-2aP-(b^2/r)P^2+q=0$. Sua solução estabilizante positiva é $P=\frac{r}{b^2}(-a+\sqrt{a^2+b^2q/r})$. Aumentar o peso de estado $q$ eleva $P$ e torna a realimentação ótima mais agressiva, enquanto aumentar o peso de controle $r$ reduz $P$ e diminui o esforço de controle.

## Variância de regime permanente do filtro de Kalman-Bucy

Para o filtro de Kalman-Bucy escalar com decaimento da planta $a>0$, ganho de medição $c$, intensidade de processo $q$ e intensidade de medição $r$, a variância de regime permanente resolve $-2aP-(c^2/r)P^2+q=0$. A solução positiva é $P=\frac{r}{c^2}(-a+\sqrt{a^2+c^2q/r})$, e o ganho de Kalman é $K_f=Pc/r$. A equação é dual à equação do LQR com $b$ substituído por $c$. Menor intensidade de ruído de medição $r$ aumenta o ganho e reduz a variância, enquanto maior ruído de processo $q$ aumenta a variância.

## Norma H-infinito e robustez pelo pequeno ganho

A norma H-infinito mede o maior ganho senoidal de regime permanente de uma função de transferência estável em todas as frequências. Para uma matriz de transferência de sensibilidade em malha fechada $S$ com pico de magnitude $M_s=\max_\omega\sigma_{\max}(S(j\omega))$, o teorema do pequeno ganho implica que qualquer incerteza multiplicativa de modelo estável $\Delta$ que satisfaça $\|\Delta\|_\infty<1/M_s$ preserva a estabilidade em malha fechada. A síntese H-infinito minimiza tais ganhos no pior caso, enquanto o LQG minimiza o custo quadrático esperado para um modelo estocástico nominal; nenhum dos dois critérios domina o outro em todos os projetos.

## Dedução

A equação de Riccati escalar do LQR é uma equação quadrática em $P$: $(b^2/r)P^2+2aP-q=0$. Suas raízes são $P=(-2a\pm\sqrt{4a^2+4(b^2/r)q})/(2b^2/r)$, e a raiz estabilizante toma o sinal positivo para manter $P>0$. A equação de covariância de Kalman-Bucy é obtida derivando a covariância do erro ao longo da dinâmica do filtro e igualando a derivada a zero; para $A=-a$ escalar, ela tem a forma quadrática idêntica com $b$ substituído por $c$. O limitante do pequeno ganho decorre da desigualdade triangular sobre a transferência em malha fechada $(I-T\Delta)^{-1}T$: a estabilidade é garantida se $\|T\Delta\|_\infty<1$, o que vale quando $\|\Delta\|_\infty<1/\|T\|_\infty$.

## Exemplo resolvido

Para um LQR escalar com $a=2$, $b=1$, $q=5$ e $r=1$, a solução positiva de Riccati é $P=\frac{1}{1}(-2+\sqrt{2^2+1^2\times5/1})=-2+\sqrt9=1,00$. Para um filtro de Kalman-Bucy escalar com $a=2$, $c=2$, $q=3$ e $r=1$, a variância é $P=\frac{1}{4}(-2+\sqrt{4+4\times3})=\frac{1}{4}(-2+4)=0,50$. Se um pico de sensibilidade é $M_s=1,6$, o limitante admissível de incerteza multiplicativa é $1/1,6=0,625$, que arredonda para 0,63.

## Contraexemplo

Ao resolver a equação de Riccati escalar, deve-se selecionar a raiz estabilizante positiva. Para $a=2$, $b=1$, $q=5$ e $r=1$, as raízes da quadrática são $P=1$ e $P=-5$. Escolher a raiz negativa fornece um peso de custo futuro negativo para o LQR ou uma variância negativa para um filtro de Kalman, o que é fisicamente impossível e não define um ganho de realimentação estável nem uma covariância válida. Isso mostra que a equação algébrica por si só não basta; é preciso selecionar a solução estabilizante semidefinida positiva.

### Erro comum

Erros frequentes incluem usar $B$ em vez de $C$ na equação de Riccati de Kalman-Bucy, trocar os papéis do ruído de processo $Q$ e do ruído de medição $R$ e omitir o sinal negativo na frente do termo quadrático. Outro erro é tratar a otimalidade do LQG como robustez H-infinito automática; o LQG pode ter margens garantidas ruins sob incerteza de modelo ou atraso, razão pela qual métodos H-infinito são usados quando a robustez no pior caso importa. Lembre-se também de que o H-infinito minimiza um ganho no pior caso, não um custo quadrático esperado.

## Conceitos relacionados

Esta aula se baseia em Realimentação de saída e o princípio da separação, Filtragem ótima de Wiener para sinais ruidosos, Autocorrelação e densidade espectral de potência de Wiener-Khinchin e Equações matriciais de Lyapunov para estabilidade de controle linear. Ela prepara para a síntese de controle robusto e ótimo em cursos posteriores.
