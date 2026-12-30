# Gradientes de Política

**Gradiente de política:** Para uma política parametrizada $\pi_\theta$, ascenda $\nabla_\theta J = \mathbb{E}[G_t \nabla\log\pi_\theta(a|s)]$ (REINFORCE): pondere o gradiente de score de cada ação pelo seu retorno de Monte Carlo $G_t$. É on-policy, não enviesado e de alta variância sem uma linha de base.

## Resolvido: um passo de REINFORCE

Tome a taxa de aprendizado $\alpha = 0,1$, retorno $G_t = 4$, gradiente de score $\nabla\log\pi = 0,5$:
1. Escale o retorno pelo gradiente: $4\cdot 0,5 = 2$, bons resultados empurram a ação para cima.
2. Escale pela taxa: $0,1\cdot 2 = 0,2$.
3. Atualize: $\theta \leftarrow \theta + 0,2$, aumentando a probabilidade de uma ação que retornou 4.

Assim, REINFORCE é uma imitação ponderada pela recompensa do próprio comportamento do agente: repita o que funcionou, na proporção de quão bem funcionou.

## Resolvido: subtraindo uma linha de base

Tome o valor do estado $V = 5$ com valores de ação $Q = 7$ e $Q = 3$:
1. Vantagens: $7 - 5 = 2$ para a boa ação, $3 - 5 = -2$ para a ruim.
2. A atualização agora empurra as ações em relação à média, acima da média para cima, abaixo da média para baixo, em vez de empurrar tudo para cima pelo seu retorno bruto.
3. A linha de base não adiciona viés (ela não depende da ação), mas reduz a variância: o aprendizado não oscila mais com a bondade intrínseca do estado.

Assim, a vantagem $A = Q - V$ centra o sinal: a linha de base absorve a sorte do estado, o resíduo julga a ação.

## Quando os gradientes precisam de estrutura

O REINFORCE puro em episódios longos se afoga em variância; métodos ator-crítico aprendem a linha de base (crítico) junto com a política (ator), e o PPO limita o objetivo substituto para permanecer próximo da política atual. Adicione bônus de entropia para manter a exploração viva; a pura explotação colapsa cedo.
