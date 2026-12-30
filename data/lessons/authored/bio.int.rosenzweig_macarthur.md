# Ciclos-limite de Rosenzweig-MacArthur e o paradoxo do enriquecimento

Substituir a predação linear em Lotka-Volterra por uma resposta saturante de Holling do Tipo II dá origem ao modelo de Rosenzweig-MacArthur. O equilíbrio interior pode perder estabilidade por meio de uma bifurcação de Hopf quando a capacidade de suporte se torna grande, produzindo um ciclo-limite estável. Essa desestabilização contraintuitiva pelo enriquecimento é chamada de paradoxo do enriquecimento.

## Hipóteses do modelo

O modelo tem densidade de presas $N\ge 0$ com crescimento logístico $rN(1-N/K)$ e densidade de predadores $P\ge 0$ com resposta funcional $f(N)=aN/(1+ahN)$. As equações são $\dot N=rN(1-N/K)-f(N)P$ e $\dot P=e f(N)P-mP$, em que $e>0$ é a eficiência de conversão e $m>0$ é a mortalidade dos predadores. Os parâmetros $a,h,r,K>0$ são constantes e o sistema é bem misturado.

## Equações de Rosenzweig-MacArthur e equilíbrio interior

Em um equilíbrio positivo de predadores, $\dot P=0$ dá $e f(N^*)=m$, logo $\frac{eaN^*}{1+ahN^*}=m$. Resolvendo, obtém-se $N^*=\frac{m}{a(e-mh)}$, que é positivo apenas quando $e>mh$. Em $\dot N=0$, o equilíbrio de predadores é $P^*=\frac{rN^*(1-N^*/K)}{f(N^*)}$. Como $f(N^*)=m/e$ no ponto de crescimento nulo das presas, isso se torna $P^*=\frac{er}{m}N^*(1-N^*/K)$. Um equilíbrio interior positivo exige $0<N^*<K$, o que impõe um limite superior $K>N^*$ para a coexistência.

## Dedução

### Estabilidade e a bifurcação de Hopf

O jacobiano em $(N^*,P^*)$ tem entradas $J_{11}=r(1-2N^*/K)-P^*f'(N^*)$, $J_{12}=-f(N^*)=-m/e$, $J_{21}=eP^*f'(N^*)$ e $J_{22}=e f(N^*)-m=0$. Seu determinante é $D=-J_{12}J_{21}=mP^*f'(N^*)>0$, de modo que a estabilidade depende do traço $T=J_{11}$. Escreva $x=ahN^*$. Como $f'(N^*)=f(N^*)/[N^*(1+x)]$ e $P^*=rN^*(1-N^*/K)/f(N^*)$, o traço se torna $T=r(1-2N^*/K)-r(1-N^*/K)/(1+x)$. Igualando $T=0$ e multiplicando por $1+x$, obtém-se $x=(1+2x)N^*/K$, logo $K_H=N^*(2+1/x)=2N^*+\frac{1}{ah}$. Para $K<K_H$ o equilíbrio é localmente estável, em $K=K_H$ um par de autovalores puramente imaginários sinaliza uma bifurcação de Hopf e, para $K>K_H$, um ciclo-limite estável envolve o equilíbrio instável.

## Paradoxo do enriquecimento

O paradoxo do enriquecimento afirma que aumentar a capacidade de suporte $K$ pode desestabilizar um equilíbrio predador-presa mesmo que haja mais alimento disponível. No modelo, o valor crítico $K_H=2N^*+\frac{1}{ah}$ marca onde o enriquecimento dispara a bifurcação de Hopf. Ampliar $K$ além de $K_H$ não elimina a coexistência, mas substitui o estado estacionário por ciclos-limite de grande amplitude cujos vales podem se aproximar de zero presas, aumentando o risco de extinção em ambientes estocásticos. O mecanismo é que a predação saturante não consegue acompanhar o rápido crescimento das presas em alta capacidade de suporte, permitindo explosões populacionais de presas que ultrapassam o limite e depois colapsam sob a pressão dos predadores. O paradoxo é um alerta matemático de que um suprimento de recursos mais rico não implica necessariamente uma comunidade mais estável.

## Exemplo resolvido

Tome $a=2$, $h=0,2$, $e=0,8$, $m=0,1$ e $r=0,5$. Então $e-mh=0,8-0,02=0,78$ e $N^*=0,1/(2\cdot 0,78)\approx 0,0641$. O limiar de Hopf é $K_H=2N^*+1/(ah)\approx 0,1282+2,5=2,6282$. Se $K=1$, então $K<K_H$ e o equilíbrio interior é localmente estável. Se $K=4$, então $K>K_H$ e o equilíbrio é instável porque a bifurcação de Hopf ocorreu. Em $N=0,2$, $P=0,3$ e $K=4$, a alimentação é $f(0,2)=\frac{2\cdot 0,2}{1+2\cdot 0,2\cdot 0,2}\approx 0,370$, enquanto o crescimento logístico das presas é $0,5\cdot 0,2(1-0,2/4)=0,095$, de modo que a predação excede ligeiramente o recrutamento nesse ponto.

## Contraexemplo e limitações

O paradoxo depende da forma da resposta funcional. Com uma resposta linear de Lotka-Volterra não há capacidade de suporte $K$ no modelo nem desestabilização de Hopf pelo enriquecimento. Com refúgio forte para as presas ou resposta do Tipo III em baixa densidade, o limiar de Hopf se desloca e a estabilização é possível. O modelo também supõe resposta numérica instantânea dos predadores; a reprodução atrasada dos predadores pode desestabilizar mesmo com $K$ menor. Por fim, um ciclo-limite estável não é automaticamente extinção, mas se o ciclo tocar o zero o modelo determinístico deixa de valer e a extinção estocástica se torna possível.

### Erro comum

Os estudantes frequentemente pensam que o enriquecimento sempre aumenta a abundância de equilíbrio de ambas as espécies. Abaixo de $K_H$ o equilíbrio dos predadores cresce com $K$, pois $N^*$ é independente de $K$ e $P^*$ aumenta com $K$, mas acima de $K_H$ o atrator é um ciclo em vez de um ponto fixo. Outro erro comum é omitir a correção do tempo de manipulação e colocar o limiar de Hopf em $K=2N^*$, quando o valor correto é $K=2N^*+1/(ah)$. Por fim, podem substituir $f(N^*)=m$ em vez de $m/e$ ao aplicar a condição de crescimento nulo dos predadores.

## Conceitos relacionados

Esta aula se apoia em respostas de Holling do Tipo II e bifurcações de Hopf. Ela se conecta a ciclos-limite, estabilidade de teias alimentares e mudanças de regime induzidas por colheita.
