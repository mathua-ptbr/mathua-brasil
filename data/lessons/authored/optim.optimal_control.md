# Problemas de controle ótimo

Um problema de controle ótimo escolhe um sinal de controle que conduz um sistema dinâmico enquanto minimiza um custo. O estado evolui segundo uma equação diferencial, o controle é limitado e o custo se acumula ao longo do tempo.

## Os três ingredientes

Um modelo de dinâmica associa o estado e o controle a uma derivada do estado. Um custo corrente penaliza o estado e o controle a cada instante. Um custo terminal penaliza o estado final, e o horizonte é fixo ou livre.

## A variável de decisão

A incógnita é uma função do tempo, não um vetor. Discretizar o horizonte a transforma em um vetor finito, e a discretização é uma escolha de modelagem que altera o conjunto viável.

## As restrições

Limites de controle, limites de estado e restrições de trajetória aparecem todos como inequações pontuais. Uma restrição de trajetória acopla cada instante, e é isso que separa o controle ótimo de um conjunto de otimizações independentes.

Para verificar sua compreensão, defina a dinâmica, escolha uma função de controle e limite o controle.

Um problema de controle ótimo é uma otimização sobre funções, e todo método prático é uma escolha sobre como tornar isso finito.
