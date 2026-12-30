# Perda de habitat e dívida de extinção em metapopulações

Destruir habitat remove tanto manchas ocupadas quanto vazias e reduz a fração disponível para colonização. No modelo de Levins, a perda permanente de habitat diminui a ocupação de equilíbrio e cria um limiar crítico de destruição além do qual a metapopulação se extingue. Mesmo abaixo do limiar, a aproximação ao novo equilíbrio leva tempo, de modo que uma população pode persistir temporariamente após perder habitat, embora esteja fadada ao declínio eventual, fenômeno chamado de dívida de extinção.

## Hipóteses do modelo

Estenda o modelo de Levins permitindo que uma fração $h\in[0,1)$ da paisagem original fique permanentemente indisponível para reprodução. A fração de habitat disponível é $1-h$. A colonização ocorre apenas dentro das manchas disponíveis, então as manchas vazias disponíveis têm fração $(1-h)-p$, em que $p$ é a ocupação como fração da paisagem original. O modelo é $\frac{dp}{dt}=cp(1-h-p)-ep$ com $c>0$ e $e>0$. A perda de habitat é fixa no tempo e as manchas são homogêneas.

## Perda de habitat no modelo de Levins

Com a fração de habitat $h$ removida, as manchas vazias disponíveis são $(1-h)-p$. A colonização é $cp[(1-h)-p]$ e a extinção é $ep$. Portanto, $\frac{dp}{dt}=cp(1-h-p)-ep$. Os equilíbrios satisfazem $p[c(1-h-p)-e]=0$. Além da extinção $p=0$, existe um equilíbrio positivo quando $c(1-h)>e$, e ele é igual a $p^*=1-h-\frac{e}{c}$. A ocupação de equilíbrio diminui na mesma proporção que $h$ quando a extinção e a colonização são fixas. A perda de habitat age como uma redução da taxa efetiva de colonização de $c$ para $c(1-h)$ no termo de crescimento a baixa densidade.

## Limiar de extinção e dívida de extinção

A ocupação positiva exige $1-h-e/c>0$, então a fração crítica de perda de habitat é $h_c=1-\frac{e}{c}$ para $c>e$. Em $h=h_c$, o equilíbrio não nulo colide com zero em uma bifurcação transcrítica; para $h>h_c$, o único equilíbrio não negativo é a extinção. Se o habitat for perdido em um único passo até algum $h<h_c$, a população inicialmente permanece e depois declina em direção ao $p^*$ menor, criando uma dívida de extinção cujo tamanho varia de zero até a ocupação antiga $1-e/c$. Se uma perda adicional posterior ultrapassar $h_c$, a dívida se concretiza como extinção regional. Como a ocupação diminui com $h$ mesmo abaixo do limiar, as espécies podem parecer persistir por muitas gerações em uma paisagem que já não pode sustentá-las indefinidamente.

## Dedução

### Tempo de relaxação em direção ao novo equilíbrio

Perto do novo equilíbrio positivo $p^*=1-h-e/c$, escreva $p=p^*+u$. A derivada de $f(p)=cp(1-h-p)-ep$ é $f'(p)=c(1-h)-2cp-e$. Em $p^*$, isso se torna $f'(p^*)=c(1-h)-2c(1-h-e/c)-e=-c(1-h)+e=-cp^*$. Assim, pequenos desvios decaem exponencialmente como $u(t)\approx u(0)e^{-cp^* t}$ com constante de tempo de relaxação $\tau=\frac{1}{cp^*}=\frac{1}{c(1-h)-e}$. À medida que $h$ se aproxima de $h_c$ por baixo, $p^*\to 0$ e $\tau\to\infty$: a recuperação desacelera drasticamente perto do limiar de extinção. O mesmo fator descreve quanto tempo a dívida de extinção leva para ser quitada após um evento de perda de habitat.

## Exemplo resolvido

Seja $c=0.5$ por ano e $e=0.2$ por ano. O limiar de extinção é $h_c=1-0.2/0.5=0.6$, então 60 por cento de perda de habitat é crítico. Se $h=0.3$, então $p^*=1-0.3-0.2/0.5=0.7-0.4=0.3$, então 30 por cento da paisagem original permanece ocupada. O tempo de relaxação é $\tau=\frac{1}{c p^*}=\frac{1}{0.5\cdot 0.3}=\frac{1}{0.15}\approx 6.67$ anos. Em $h=0.5$, logo abaixo do limiar, $p^*=1-0.5-0.4=0.1$ e $\tau=1/(0.5\cdot 0.1)=20$ anos, mostrando a desaceleração perto do colapso.

## Contraexemplo e limitações

A dependência linear de $p^*$ em relação a $h$ é uma característica do modelo simples de Levins; modelos com efeitos de área de mancha ou resgate podem produzir limiares não lineares. A equação supõe que o habitat destruído é perdido permanentemente e que as manchas restantes são homogêneas em qualidade. Se $h>h_c$, a fórmula fornece $p^*<0$, o que não é um equilíbrio. Por fim, o modelo trata a perda de habitat como instantânea; a perda gradual altera a trajetória transiente e o acúmulo da dívida, mas não a localização final do limiar sob parâmetros constantes.

### Erro comum

Os estudantes frequentemente calculam o limiar de extinção como $h_c=e/c$ em vez de $1-e/c$, que é a fração de manchas vazias antes da destruição, e não a fração de perda que remove toda a capacidade restante. Outro erro é interpretar um $p^*$ positivo abaixo do limiar como segurança permanente; o próprio equilíbrio positivo é o estado de longo prazo apenas depois que a dívida é quitada, enquanto a ocupação inicial acima dele declina. Por fim, podem ignorar a desaceleração perto do limiar e subestimar o tempo até a extinção após ultrapassar $h_c$ em um modelo com atraso ou estocástico.

## Conceitos relacionados

Esta aula se baseia no modelo metapopulacional de Levins. Ela se conecta ao planejamento de conservação, à dívida de extinção e aos pontos de virada em sistemas ecológicos.
