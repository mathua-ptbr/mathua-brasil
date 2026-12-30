# A equação de Bellman

## Valor de um estado

O valor de um estado sob uma política é o retorno descontado esperado partindo desse estado. A equação de Bellman escreve esse valor de forma recursiva como a recompensa imediata mais o valor descontado do próximo estado.

Para uma transição determinística com fator de desconto gama, a relação é V(s) igual a r mais gama vezes V(s linha). A substituição repetida expande o valor na soma descontada das recompensas futuras.

## Otimalidade

A equação de otimalidade de Bellman substitui a ação tomada pela política pelo máximo sobre as ações. O valor ótimo de um estado é a maior recompensa imediata mais o valor descontado do próximo estado disponível a partir desse estado.

Essa equação é uma condição de ponto fixo. A iteração de valor aplica o lado direito repetidamente e converge para o valor ótimo quando o fator de desconto é menor que um.

## Valores de estado-ação

A forma de valor de ação registra o valor de tomar uma ação específica em um estado e depois seguir a política ótima. É a quantidade estimada pelo Q-learning tabular.

Uma representação tabular armazena um número para cada par estado-ação, então um problema com S estados e A ações precisa de S vezes A entradas.
