# Controle preditivo baseado em modelo

O controle preditivo baseado em modelo resolve um problema de controle ótimo de horizonte finito a cada amostra, aplica a primeira ação de controle e repete. O horizonte recua, de modo que o plano é sempre recalculado a partir do estado medido.

## O horizonte móvel

A cada passo, o controlador resolve um problema ao longo de uma janela de passos futuros usando o estado atual como condição inicial. Apenas a primeira entrada é aplicada, e a próxima medição reinicia o problema.

## Restrições

Os limites de estado e de entrada entram diretamente no problema de horizonte finito, o que é a principal vantagem em relação a uma lei de realimentação fixa. Os limites tornam o problema um programa quadrático com restrições de desigualdade em cada passo da janela.

## Viabilidade e estabilidade

Uma restrição terminal ou um custo terminal é o que transforma a viabilidade repetida em uma prova de estabilidade. Sem uma delas, o controlador pode ser viável a cada passo e ainda assim não convergir.

Para verificar seu entendimento, resolva ao longo de uma janela, limite o estado e adicione uma restrição terminal.

O controle preditivo é uma estratégia para incorporar restrições, e uma condição terminal é o que faz da resolução repetida um controlador estabilizante, e não uma sequência de boas decisões.
