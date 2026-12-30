# Recalls perfeito e teorema da equivalência de Kuhn

Estratégias comportamentais especificam randomizações independentes em cada conjunto de informação, enquanto estratégias mistas randomizam sobre planos puros completos. Quando um jogador tem recall perfeito, o teorema de Kuhn diz que as duas representações induzem o mesmo conjunto de distribuições de resultados. Estratégias comportamentais são mais convenientes para o jogo sequencial porque não exigem correlacionar ações entre nós distantes.

## Estratégias puras versus estratégias de comportamento

Uma estratégia pura atribui uma ação a cada conjunto de informação. Se um jogador com recall perfeito tem $h$ conjuntos de informação e $a$ ações disponíveis em cada um, há $a^h$ estratégias puras. Por exemplo, $h=4$ conjuntos de informação com 2 ações cada dão $2^4=16$ estratégias puras. Uma estratégia comportamental, em vez disso, especifica uma distribuição de probabilidade sobre as ações separadamente em cada conjunto de informação, como escolher a ação $A$ com probabilidade de 70 por cento em cada nó de forma independente.

## Probabilidades de caminho sob jogo comportamental

Sob uma estratégia comportamental, a probabilidade de um caminho através de vários nós de decisão é o produto das probabilidades locais das ações. Se as probabilidades das ações ao longo de um caminho são $p,q,r$ por cento, a probabilidade do caminho é
$$\frac{p}{100}\cdot\frac{q}{100}\cdot\frac{r}{100}.$$
Multiplicando por $N$ execuções independentes, obtém-se o número esperado que segue o caminho. Por exemplo, com $p=40$, $q=50$, $r=60$ por cento e 1000 execuções, a contagem esperada é $1000\cdot0.4\cdot0.5\cdot0.6=120$. Multiplicar as probabilidades locais é válido porque as randomizações ocorrem em conjuntos de informação distintos.

## Pagamento esperado de uma estratégia de comportamento

Em uma pequena árvore de decisão, um jogador primeiro randomiza entre um pagamento terminal imediato $u_1$ e um nó de continuação, escolhendo o ramo imediato com probabilidade $p$ por cento. No nó de continuação, o jogador escolhe entre $u_2$ e $u_3$ com probabilidade $q$ por cento em $u_2$. O pagamento esperado é
$$E=\frac{p}{100}u_1+\left(1-\frac{p}{100}\right)\left[\frac{q}{100}u_2+\left(1-\frac{q}{100}\right)u_3\right].$$
Por exemplo, com $p=50$, $q=40$, $u_1=100$, $u_2=200$, $u_3=0$, o valor de continuação é $0.4(200)=80$ e a expectativa total é $0.5(100)+0.5(80)=90$. A randomização comportamental mantém os pagamentos e as probabilidades lineares nas escolhas locais.

## Definição

Seja $I_i$ a coleção de conjuntos de informação do jogador $i$. Uma estratégia comportamental para o jogador $i$ é uma aplicação $b_i$ que associa a cada $I\in I_i$ uma distribuição de probabilidade $b_i(\cdot\mid I)$ sobre as ações disponíveis em $I$. Um jogador tem recall perfeito se, em cada conjunto de informação, o jogador lembra de toda a informação passada e de todas as suas próprias ações passadas. O teorema de Kuhn afirma que, em um jogo finito na forma extensiva com recall perfeito, o conjunto de distribuições de resultados de estratégias mistas é igual ao conjunto de distribuições de resultados de estratégias comportamentais para cada jogador.

## Dedução

Para um único jogador com recall perfeito, cada estratégia pura seleciona uma ação em cada conjunto de informação. Uma estratégia mista atribui uma probabilidade $\mu(s)$ a cada estratégia pura $s$, e a probabilidade induzida de uma sequência de ações nos conjuntos de informação visitados é a soma de $\mu(s)$ sobre todas as estratégias puras consistentes com essas ações. Uma estratégia comportamental induz a mesma probabilidade de caminho multiplicando as probabilidades condicionais em cada conjunto de informação visitado. Reciprocamente, dada uma estratégia mista, pode-se definir probabilidades comportamentais em cada conjunto de informação como a probabilidade condicional da ação prescrita dado que o conjunto de informação é alcançado, o que está bem definido porque o recall perfeito torna as ações passadas que levam até lá independentes das escolhas futuras. A igualdade de todas as probabilidades de caminho terminais dá a equivalência dos pagamentos esperados para toda continuação.

## Exemplo resolvido

Um jogador age em dois conjuntos de informação, cada um com as ações Esquerda e Direita. O jogador tem $2^2=4$ estratégias puras: EE, ED, DE e DD. Suponha que o jogador use probabilidades comportamentais $p=60$ por cento em Esquerda no primeiro nó e $q=80$ por cento em Esquerda no segundo. A probabilidade do caminho Esquerda e depois Esquerda é $0.6\cdot0.8=0.48$, de Esquerda e depois Direita é $0.6\cdot0.2=0.12$, de Direita e depois Esquerda é $0.4\cdot0.8=0.32$ e de Direita e depois Direita é $0.4\cdot0.2=0.08$. Essas probabilidades somam 1 e são exatamente as probabilidades induzidas pela estratégia mista equivalente que coloca probabilidade 0.48 em EE, 0.12 em ED, 0.32 em DE e 0.08 em DD.

## Contraexemplo

A equivalência de Kuhn falha sem recall perfeito. Suponha que um jogador primeiro escolha entre Esquerda e Direita, depois esqueça qual ação foi escolhida e, em um conjunto de informação unificado, escolha entre Parar e Continuar. Sob uma estratégia comportamental, a ação posterior é independente da anterior, então o jogador não pode condicionar o jogo posterior à escolha anterior. Uma estratégia mista sobre planos completos pode correlacionar as duas escolhas, por exemplo jogando Continuar apenas após Esquerda, produzindo uma distribuição de resultados que nenhuma estratégia comportamental consegue igualar.

### Erro comum

Os estudantes às vezes multiplicam probabilidades associadas a ações que ocorrem em ramos mutuamente exclusivos, ou tratam as probabilidades comportamentais em conjuntos de informação diferentes como dependentes. No jogo comportamental, cada conjunto de informação tem sua própria distribuição local, e as probabilidades de caminho se multiplicam apenas ao longo da sequência de nós visitados.

## Conceitos relacionados

Esta aula se baseia em Jogos na forma extensiva e conjuntos de informação e em Estratégias mistas e pagamentos esperados.
