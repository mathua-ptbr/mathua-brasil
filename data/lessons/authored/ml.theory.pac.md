# Aprendizado PAC

O aprendizado provavelmente aproximadamente correto busca uma hipótese que esteja próxima da melhor da classe com alta probabilidade. A complexidade de amostra indica quantos dados essa garantia exige.

## A garantia

O aprendiz retorna uma hipótese com erro no máximo \(\epsilon\) com probabilidade de pelo menos \(1-\delta\). Ambos os parâmetros são escolhidos pelo usuário.

## O limite de amostra

Para uma classe finita, o limite cresce como \(\log|H|/\epsilon\) mais um termo de confiança. A dependência em relação a \(\epsilon\) é inversa, não inversa ao quadrado.

## Realizabilidade

Quando a classe contém uma hipótese perfeita, o limite melhora. O caso agnóstico paga pela possibilidade de que nenhuma hipótese se ajuste.

Para verificar sua compreensão, nomeie épsilon, conte a classe e suponha um ajuste perfeito.

O aprendizado PAC converte um erro e uma confiança desejados em um tamanho de amostra.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância não se resolver, refaça-a com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
