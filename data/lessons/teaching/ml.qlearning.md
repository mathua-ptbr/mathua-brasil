# Q-Learning

**Q-learning:** Aprenda valores de ação $Q(s, a)$ off-policy e sem modelo por meio da atualização de Bellman $Q(s,a) \leftarrow Q(s,a) + \alpha[r + \gamma\max_{a'}Q(s',a') - Q(s,a)]$. Aja de forma gulosa em $Q$; aprenda a partir de qualquer comportamento suficientemente exploratório.

## Exemplo resolvido: uma atualização de Bellman

Tome $Q(s, a) = 0$, taxa de aprendizado $\alpha = 0,5$, recompensa $r = 2$, fator de desconto $\gamma = 0,9$, melhor valor seguinte $\max Q(s', a') = 4$:
1. Forme o alvo: $2 + 0,9\cdot 4 = 5,6$, recompensa imediata mais o melhor valor futuro descontado.
2. Calcule a surpresa: $5,6 - 0 = 5,6$.
3. Atualize pela metade: $Q \leftarrow 0 + 0,5\cdot 5,6 = 2,8$.

Assim, cada atualização puxa $Q$ em direção a um alvo de um passo à frente: a recompensa agora mais o melhor que o agente pode fazer em seguida.

## Exemplo resolvido: lendo a política gulosa

Tome um estado com valores $Q$ $[1, 5, 3]$ sobre três ações:
1. A ação gulosa é o $\arg\max$: ação 2 com valor 5.
2. Com exploração $\epsilon = 0,1$, o agente explota com probabilidade 0,9 e tenta uma ação aleatória com probabilidade 0,1.
3. À medida que $Q$ converge para $Q^*$, a política gulosa converge para a ótima; o aprendizado é off-policy (os valores assumem futuro guloso) enquanto o comportamento permanece exploratório.

Assim, política e aprendizado se desacoplam: comporte-se de forma épsilon-gulosa, avalie como se fosse totalmente guloso a partir do próximo passo.

## Quando o max se volta contra você

O $\max$ no alvo é otimista: superestimativas ruidosas são selecionadas e propagadas, causando viés de superestimação. O Double Q-learning separa a seleção da avaliação com dois estimadores; mantenha o estimador único apenas onde o ruído é baixo.
