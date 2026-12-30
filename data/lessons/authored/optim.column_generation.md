# Geração de colunas

A geração de colunas resolve um programa com colunas demais para serem escritas. Um mestre restrito carrega algumas colunas e um problema de precificação encontra a próxima coluna útil.

## Colunas demais

O programa completo tem uma variável para cada membro de um conjunto enorme. A maioria dessas variáveis é zero no ótimo, então apenas algumas precisam existir.

## O problema de precificação

O dual do mestre restrito fornece os preços. A precificação procura a coluna com o custo reduzido mais negativo sob esses preços.

## O mestre restrito

O mestre contém as colunas encontradas até agora e é resolvido até a otimalidade a cada rodada. Ele cresce em uma coluna por preço que melhora, até que nenhum seja negativo.

Para verificar seu entendimento, pegue o custo da coluna, compare os custos reduzidos e conte as colunas adicionadas.

A precificação é onde a estrutura da aplicação entra. Um oráculo de precificação rápido é o que torna o método prático.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se resolver, refaça-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
