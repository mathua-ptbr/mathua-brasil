# A Propriedade Sem Memória

**Sem memória:** Um tempo de vida é sem memória quando $P(X > s + t \mid X > s) = P(X > t)$ para todos os $s$ e $t$ positivos. As distribuições geométrica e exponencial têm essa propriedade.

## Sem memória do passado

A probabilidade condicional de que o tempo de vida ultrapasse $s + t$, dado que já ultrapassou $s$, é igual à probabilidade incondicional de ultrapassar $t$. A idade não carrega informação: um item usado é tão bom quanto um novo, no modelo. Essa é uma hipótese forte que se ajusta a tempos de espera entre eventos independentes e a contagens discretas de sucessos, e é claramente falsa para uma máquina que se desgasta.

## Resolvido: a distribuição geométrica

Para uma variável geométrica que conta tentativas até o primeiro sucesso, $P(X > n) = (1-p)^n$. Então $P(X > s + t \mid X > s) = (1-p)^{s+t}/(1-p)^s = (1-p)^t = P(X > t)$. O cálculo funciona porque as probabilidades de sobrevivência são potências, de modo que a razão depende apenas do tempo restante. A distribuição exponencial tem a mesma estrutura de potências no tempo contínuo.

## Por que apenas duas distribuições

A equação sem memória força a função de sobrevivência a satisfazer $S(s+t) = S(s)S(t)$, e as únicas soluções não negativas bem comportadas são exponenciais. Tentativas discretas dão a distribuição geométrica; o tempo contínuo dá a exponencial. Essa unicidade é o motivo pelo qual a propriedade é uma afirmação forte de modelagem, e não uma conveniência geral: adotá-la compromete o modelo com uma única forma.
