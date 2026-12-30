# Métodos Ator-Crítico

**Ator-crítico:** Um ator mantém a política $\pi_\theta(a|s)$; um crítico mantém uma linha de base de valor $V_w(s)$. As atualizações seguem a vantagem $A = Q - V$: o ator sobe a vantagem, o crítico ajusta os valores. O A2C executa atores de forma síncrona em paralelo; o DDPG estende a divisão para ações contínuas.

## Resolvido: um erro de TD

Tome a recompensa $r = 1$, o fator de desconto $\gamma = 0.9$, o próximo valor $V(s') = 10$, o valor atual $V(s) = 8$:
1. Faça o bootstrap do alvo: $1 + 0.9\cdot 10 = 10$.
2. Subtraia a estimativa atual: $10 - 8 = 2$, o erro de TD, uma vantagem de uma amostra.
3. O crítico avança em direção a 10; o ator aumenta a probabilidade da ação tomada em proporção a 2.

Assim, o erro de TD cumpre dupla função: perda do crítico e peso do ator, um número, duas atualizações.

## Resolvido: vantagem sobre o retorno bruto

Tome $Q = 7$ para a ação tomada com $V = 5$ para o estado:
1. Vantagem: $7 - 5 = 2$, a ação superou a média do seu estado em 2.
2. A Estimação Generalizada de Vantagem combina retornos de múltiplos passos para equilibrar viés e variância em torno desse sinal.
3. O A2C faz a média de tais atualizações sobre atores paralelos de forma síncrona, suavizando o gradiente sem dados desatualizados (fora da política).

Assim, o crítico centraliza o aprendizado: retornos brutos carregam a sorte do estado, vantagens carregam a qualidade da ação.

## Quando as ações se tornam contínuas

Políticas discretas produzem probabilidades por ação, mas o controle contínuo precisa de densidades ou mapeamentos determinísticos: o DDPG combina um ator determinístico com um crítico Q e explora por meio de ruído. Use o ator-crítico padrão para ações discretas, variantes determinísticas onde as ações são contínuas.
