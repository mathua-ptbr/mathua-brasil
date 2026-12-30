# Jogos infinitamente repetidos e payoffs descontados

Quando um jogo de etapa se repete sem uma data terminal conhecida, os jogadores descontam os payoffs futuros por um fator $\delta\in(0,1)$. O valor presente descontado de um fluxo infinito converge porque $\delta^T\to0$. Horizontes infinitos evitam o efeito de desintegração do último período e permitem que a cooperação seja sustentada quando os jogadores são suficientemente pacientes.

## Valor presente descontado de um payoff constante

Se um jogador recebe payoff $u$ em todos os períodos a partir de agora e desconta por $\delta$, o valor presente é
$$V=\sum_{t=0}^{\infty}\delta^t u=\frac{u}{1-\delta}.$$
Por exemplo, com $\delta=4/5$ e $u=30$, o valor é $30/(1/5)=150$. Se o mesmo fluxo começar um período depois, ele é multiplicado por $\delta$, resultando em $\delta u/(1-\delta)=120$. A série geométrica converge porque $|\delta|<1$.

## Valores de continuação e payoffs atrasados

Um payoff de continuação prometido a partir do próximo período tem valor presente $\delta u/(1-\delta)$ em vez de $u/(1-\delta)$. Com fator de desconto $\delta=a/b$, isso é igual a
$$\frac{a\,u}{b-a}.$$
Por exemplo, com $\delta=2/3$ e $u=10$, a perpetuidade imediata é $10/(1/3)=30$ e o fluxo atrasado é $(2/3)(30)=20$. Valores de continuação entram nas comparações de incentivos porque um desvio hoje altera os payoffs a partir de amanhã.

## Fluxos de payoff alternados

Quando os payoffs alternam entre $a$ nos períodos ímpares e $b$ nos períodos pares com fator de desconto $\delta$, o valor presente soma duas séries geométricas:
$$V=\frac{a+\delta b}{1-\delta^2}.$$
Por exemplo, com $a=6$, $b=3$ e $\delta=1/2$, $V=(6+1,5)/(3/4)=10$. De forma equivalente, emparelhe cada período ímpar com o período par seguinte para obter uma série geométrica de razão $\delta^2$. Fluxos alternados surgem quando o jogo percorre diferentes perfis de etapa em ciclos.

## Definição

Um jogo infinitamente repetido consiste em um jogo de etapa $G$ jogado nos períodos $t=0,1,2,\dots$ com um fator de desconto comum $\delta\in(0,1)$. Uma história no período $t$ é uma sequência de $t$ perfis de ações passados. Uma estratégia associa cada história finita a uma ação de etapa, e o payoff descontado de um caminho $(a^t)_{t\ge0}$ é
$$V=(1-\delta)\sum_{t=0}^{\infty}\delta^t u_i(a^t)$$
na forma normalizada ou $\sum_{t=0}^{\infty}\delta^t u_i(a^t)$ na forma de valor presente. Esta lição usa o valor presente não normalizado, de modo que um fluxo constante $u$ vale $u/(1-\delta)$.

## Dedução

Seja $V=\sum_{t=0}^{\infty}\delta^t u$. Multiplique por $\delta$ para obter $\delta V=\sum_{t=1}^{\infty}\delta^t u$. Subtraindo, obtém-se $V-\delta V=u$, logo $V=u/(1-\delta)$. Para um fluxo atrasado começando em $t=1$, o valor é $\sum_{t=1}^{\infty}\delta^t u=\delta V=\delta u/(1-\delta)$. Para um fluxo alternado, separe em índices pares e ímpares: $V=\sum_{k=0}^{\infty}\delta^{2k}a+\sum_{k=0}^{\infty}\delta^{2k+1}b=(a+\delta b)/(1-\delta^2)$.

## Exemplo resolvido

Um jogo repetido paga 50 por período sob cooperação e tem fator de desconto $\delta=3/4$. A cooperação para sempre vale $50/(1-3/4)=200$. Se um jogador desviar hoje para 80 e depois receber 20 em todos os períodos seguintes, o valor do desvio é $80+\delta\cdot20/(1-\delta)=80+(3/4)(80)=140$. A cooperação é melhor porque $200>140$. A continuação atrasada de um período de 50 é $(3/4)(200)=150$, o que mostra como a paciência escala as recompensas futuras.

## Contraexemplo

A fórmula geométrica exige $|\delta|<1$. Se $\delta=1$, um fluxo de payoff positivo constante diverge e o valor presente é infinito. Se $\delta=0$, apenas o período atual importa, de modo que todo jogo repetido se reduz ao seu jogo de etapa e nenhuma recompensa futura pode sustentar a cooperação. O modelo de horizonte infinito, portanto, não está bem definido sem um fator de desconto estritamente entre zero e um.

### Erro comum

Os estudantes frequentemente esquecem de multiplicar por $\delta$ quando um fluxo começa no próximo período, ou misturam payoffs normalizados e não normalizados na mesma desigualdade. Decida uma vez se os payoffs são valores presentes brutos ou multiplicados por $(1-\delta)$ e mantenha essa convenção em todo o cálculo.

## Conceitos relacionados

Esta lição se baseia em Jogos finitamente repetidos e desintegração. Ela fornece a base para Estratégias de gatilho e limiares de paciência e Barganha de ofertas alternadas de Rubinstein.
