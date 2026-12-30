# Ruído no gradiente

O ruído no gradiente em descida estocástica vem da amostragem e é geralmente assumido limitado ou subgaussiano.

## Variância

A variância de uma estimativa de uma amostra é a variância do gradiente por amostra. Um lote a divide pelo tamanho do lote.

## Viés

A amostragem deve ser uniforme ou, de outro modo, não enviesada. Um amostrador enviesado transforma o método em descida sobre um objetivo diferente.

## Caudas pesadas

Variância limitada é mais fraca que uma suposição subgaussiana. Ruído de caudas pesadas exige truncamento ou média robusta para as mesmas garantias.

Para verificar sua compreensão, calcule a variância de um lote, calcule uma esperança e trunque um valor atípico.

O ruído é uma suposição de modelagem, e a garantia depende de qual delas vale.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusa a se resolver, refaça-a com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
