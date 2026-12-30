# Formulações Big-M

Uma formulação big-M liga ou desliga uma restrição com uma variável binária. A constante M deve ser grande o suficiente para tornar a restrição vazia quando o interruptor está desligado e o menor possível para o relaxamento.

## O mecanismo

A restrição é escrita com um termo extra igual a M vezes a binária. Quando a binária é zero, a restrição é ativa, e quando é um, o lado direito é empurrado além de qualquer valor viável.

## A escolha de M

Um M válido vem de uma cota sobre a atividade da restrição, o que exige uma análise separada. Um M arbitrariamente grande mantém o modelo correto, mas enfraquece o relaxamento e convida a problemas numéricos.

## Apertando as cotas

Cotas por restrição, restrições indicadoras e reformulações em perspectiva reduzem o M efetivo. A reformulação costuma ser a diferença entre um modelo que resolve e um que não resolve.

Para verificar seu entendimento, adicione um interruptor binário, deduza uma cota de atividade e use cotas por linha.

Big-M é uma conveniência de modelagem cuja qualidade reside inteiramente no quão apertada é a constante.
