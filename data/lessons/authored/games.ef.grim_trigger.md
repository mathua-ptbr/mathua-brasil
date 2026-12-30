# Estratégias de gatilho e limiares de paciência

Uma estratégia de gatilho sustenta a cooperação continuando a cooperar enquanto todos tiverem cooperado e mudando permanentemente para a punição após qualquer desvio. O gatilho implacável (grim trigger) é a regra mais severa desse tipo. A cooperação é um equilíbrio quando o ganho descontado de cooperar para sempre é pelo menos o pagamento por desviar uma vez e depois receber punição permanente, o que dá um limiar sobre o fator de desconto.

## Limiar de paciência para o gatilho implacável

Suponha que a cooperação pague $c$ por período, um desvio de um período pague $d$ e a punição permanente pague $p$ a partir de então, com $d>c>p$. Cooperar para sempre vale $c/(1-\delta)$, enquanto desviar hoje vale $d+\delta p/(1-\delta)$. A cooperação é sustentável quando
$$\frac{c}{1-\delta}\ge d+\frac{\delta p}{1-\delta}
\quad\Longleftrightarrow\quad
\delta\ge\frac{d-c}{d-p}.$$
Por exemplo, com $d=12$, $c=8$ e $p=2$, o limiar é $(12-8)/(12-2)=0,4$, ou 40 por cento. Qualquer fator de desconto de pelo menos 0,4 torna a cooperação ótima.

## Valor de desviar e depois cumprir a punição

Se um jogador desvia hoje para obter $d$ e recebe o pagamento de punição $p$ em todos os períodos seguintes, o valor presente é
$$V_{\text{dev}}=d+\frac{\delta p}{1-\delta}.$$
Com $\delta=a/b$ isso é igual a $d+a p/(b-a)$. Por exemplo, com $d=20$, $p=5$ e $\delta=4/5$, o valor é $20+4\cdot5=40$. Comparar esse valor de desvio com o valor da cooperação $c/(1-\delta)$ é equivalente a comparar o limiar $\delta$ com $(d-c)/(d-p)$.

## Ganho líquido de desviar e severidade da punição

O ganho líquido em valor presente de desviar hoje em relação a cooperar para sempre é
$$\Delta=\left(d+\frac{\delta p}{1-\delta}\right)-\frac{c}{1-\delta}.$$
Com $\delta=4/5$ isso se simplifica para $d+4p-5c$. A cooperação é compatível com incentivos exatamente quando $\Delta\le0$. Por exemplo, com $c=6$, $d=15$ e $p=1$, o ganho é $15+4-30=-11$, então cooperar é estritamente melhor; se a punição for fraca, com $p=5$, o ganho passa a ser $15+20-30=5>0$ e a cooperação se rompe.

## Definição

Seja $G$ um jogo repetido infinitamente com fator de desconto $\delta\in(0,1)$. O gatilho implacável para o jogador $i$ é a estratégia: cooperar no período 0 e em todos os períodos seguintes enquanto todos os perfis anteriores forem iguais ao perfil de cooperação; após qualquer história contendo um desvio, jogar a ação de punição do jogo-estágio para sempre. Um perfil de gatilho implacável é um equilíbrio perfeito em subjogos se nenhum jogador ganha ao desviar em qualquer história, o que se reduz à desigualdade de desvio único na história de cooperação e a uma condição de equilíbrio de Nash do jogo-estágio nas histórias de punição.

## Dedução

Em uma história de cooperação, seja $c$ o pagamento de cooperação do estágio, $d$ o melhor pagamento de desvio de um período e $p$ o pagamento de punição, com $d>c>p$ e a própria punição sendo um equilíbrio do estágio. Cooperar para sempre produz $V_C=c+\delta c+\delta^2c+\dots=c/(1-\delta)$. Desviar hoje e então acionar a punição a partir do próximo período dá $V_D=d+\delta p+\delta^2p+\dots=d+\delta p/(1-\delta)$. A desigualdade $V_C\ge V_D$ é equivalente a $(1-\delta)c\ge(1-\delta)d+\delta p$, que se rearranja para $\delta(d-p)\ge d-c$ e, portanto, $\delta\ge(d-c)/(d-p)$. Em qualquer história de punição, ambos os jogadores jogam um equilíbrio de Nash do estágio, então nenhum desvio adicional é lucrativo ali.

## Exemplo resolvido

Um jogo-estágio tem pagamento de cooperação $c=6$, pagamento de desvio $d=14$ e pagamento de punição $p=2$. O limiar de paciência é $(14-6)/(14-2)=8/12=2/3$, então a cooperação é sustentável exatamente quando $\delta\ge2/3$. Com $\delta=4/5$, o valor da cooperação é $6/(1/5)=30$, enquanto desviar dá $14+(4/5)(2)/(1/5)=14+8=22$. O ganho líquido de desviar é $22-30=-8$, então o gatilho implacável sustenta a cooperação. Se a punição pagasse $p=5$, desviar daria $14+20=34>30$ e a cooperação falharia.

## Contraexemplo

O gatilho implacável não sustenta a cooperação quando os jogadores são impacientes. Com os mesmos pagamentos $c=6$, $d=14$ e $p=2$, se $\delta=1/2$, o valor da cooperação é 12, enquanto desviar dá $14+1\cdot2=16$, então um jogador prefere desertar imediatamente. De modo semelhante, se a ação de punição do estágio não for um equilíbrio de Nash do jogo-estágio, um jogador pode desviar novamente durante a punição, então o perfil de gatilho não precisa ser perfeito em subjogos.

### Erro comum

Os estudantes frequentemente comparam os pagamentos de um único período $c$ e $d$ sem descontar a punição futura, ou usam a direção errada ao verificar $\delta\ge(d-c)/(d-p)$. Escreva primeiro os dois valores presentes explicitamente e só depois faça a multiplicação cruzada, após confirmar que $1-\delta>0$ e $d>p$.

## Conceitos relacionados

Esta aula se baseia em Jogos repetidos infinitamente e pagamentos descontados. Ela fornece a base para o Teorema popular para jogos repetidos.
