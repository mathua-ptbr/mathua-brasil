# Barganha de ofertas alternadas de Rubinstein

O modelo de ofertas alternadas de Rubinstein explica como dois negociadores dividem um excedente quando se alternam nas propostas e descontam o acordo futuro. A perfeição em subjogos determina uma divisão única sem que os custos de espera difiram entre os jogadores. A vantagem do proponente vem de fazer a primeira oferta, enquanto a paciência determina como o excedente se divide.

## Divisão de equilíbrio com fatores de desconto iguais

Se ambos os jogadores têm fator de desconto $\delta$ e negociam um bolo de tamanho 1, o primeiro proponente oferece ao respondente $\delta/(1+\delta)$ e fica com $1/(1+\delta)$. Para um bolo de tamanho $P$, o primeiro proponente recebe
$$\frac{P}{1+\delta}=\frac{qP}{p+q}\quad\text{quando }\delta=\frac{p}{q}.$$
Por exemplo, com $\delta=3/4$ e $P=70$, o primeiro proponente recebe $70/(1+3/4)=40$. O respondente aceita porque $\delta/(1+\delta)\cdot P$ é igual ao valor descontado de se tornar proponente após uma rejeição.

## Acordos atrasados e desconto

Se o acordo sobre o excedente $S$ for alcançado após $k$ períodos em vez de imediatamente e ambos os jogadores descontarem por $\delta$, o valor presente é $\delta^k S$. Com $\delta=1/2$, isso é $S/2^k$. Por exemplo, se $S=96$ e o acordo ocorre após $k=2$ períodos, o valor presente é $96/4=24$. No equilíbrio, o acordo ocorre imediatamente porque o atraso destrói excedente e não dá ao proponente atual nenhuma vantagem sobre fazer a mesma oferta aceitável agora.

## Risco de ruptura como desconto

Se a negociação termina entre períodos com probabilidade $q$, ou equivalentemente sobrevive com probabilidade $1-q$, um pagamento constante $u$ recebido hoje e após cada rodada sobrevivente tem valor presente esperado
<!-- verify: geometric series requires 0 < q < 1; the blind sampler tests q = 2 outside the convergence region -->
$$\sum_{t=0}^{\infty}(1-q)^t u=\frac{u}{q}.$$
Por exemplo, se a probabilidade de ruptura é 5 por cento e cada rodada sobrevivente paga 10, o valor esperado é $10/0.05=200$. O risco de ruptura torna o acordo atual mais valioso da mesma forma que um fator de desconto.

## Definição

No jogo de barganha de ofertas alternadas de Rubinstein, dois jogadores negociam um excedente de tamanho $P>0$ ao longo dos períodos $t=0,1,2,\dots$. Nos períodos pares, o jogador 1 propõe uma divisão; nos períodos ímpares, o jogador 2 propõe. Um respondente ou aceita, encerrando o jogo com a divisão proposta, ou rejeita e se torna o próximo proponente. Um jogador com fator de desconto $\delta_i\in(0,1)$ avalia um pagamento $x$ recebido $t$ períodos depois como $\delta_i^t x$. O conceito de equilíbrio é o equilíbrio perfeito em subjogos.

## Dedução

Com fatores de desconto iguais $\delta$, seja $x$ a parte que o proponente atual fica e $1-x$ a parte oferecida ao respondente. Se o respondente rejeitar, então no próximo período o respondente se torna proponente e recebe $x$ do bolo, que vale $\delta x$ hoje. O respondente aceita exatamente quando $1-x\ge\delta x$, então o proponente oferece a menor quantia aceitável $1-x=\delta/(1+\delta)$. O proponente fica com $x=1/(1+\delta)$. Essa estratégia é estacionária e satisfaz a perfeição em subjogos em todas as histórias, porque o jogo de continuação tem a mesma estrutura.

## Exemplo resolvido

Dois jogadores negociam um bolo de tamanho $P=90$ e ambos descontam pagamentos futuros por $\delta=2/3$. O primeiro proponente oferece ao respondente $\delta/(1+\delta)$ do bolo, que é $(2/3)/(5/3)=2/5$, ou 36. O primeiro proponente fica com $90-36=54$. Se o respondente rejeitar, no próximo período o respondente se torna proponente e pode ficar com 54 do bolo, descontado para $(2/3)(54)=36$, exatamente igual à oferta atual, então o respondente aceita.

## Contraexemplo

O acordo imediato falha se um jogador tem todo o poder de barganha a partir de uma opção externa ou se os fatores de desconto criam múltiplos equilíbrios sob convenções de aceitação diferentes. Por exemplo, em um jogo de ultimato de um período em que o respondente aceita qualquer oferta não negativa, o proponente fica com o bolo inteiro; a condição de indiferença de Rubinstein se rompe porque a continuação após rejeição não é um jogo de barganha semelhante. Do mesmo modo, se um jogador tem $\delta_1=0$, esse jogador valoriza apenas o pagamento imediato e a fórmula de divisão interior deixa de se aplicar.

### Erro comum

Os estudantes frequentemente dão ao primeiro proponente $\delta/(1+\delta)$ em vez de $1/(1+\delta)$, invertendo quem tem a vantagem de agir primeiro. Deduza a oferta a partir da indiferença do respondente no próximo período e verifique que o proponente fica com a maior parte quando $\delta<1$.

## Conceitos relacionados

Esta aula se baseia em Jogos infinitamente repetidos e pagamentos descontados.
