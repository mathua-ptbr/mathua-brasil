# Robustez certificada

A robustez certificada prova que nenhuma perturbação dentro de uma região altera uma predição. O certificado é um raio, e ele vale para toda entrada dentro desse raio.

## A cota da margem

Um classificador com margem \(m\) e constante de Lipschitz \(L\) é certificado dentro de \(m/L\). Uma margem maior ou uma constante menor ampliam o certificado.

## Suavização aleatorizada

A suavização gaussiana certifica um raio a partir da probabilidade da classe principal. Mais amostras tornam mais precisa a estimativa dessa probabilidade.

## O custo

A certificação geralmente é feita por entrada. Um conjunto de teste com \(n\) entradas precisa de \(n\) certificados, cada um com sua própria otimização ou amostragem.

Para verificar sua compreensão, leia a margem, amostre o ruído e certifique uma entrada.

Um certificado substitui um ataque empírico por uma prova sobre uma região.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com números menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem das operações, não uma aproximação.
