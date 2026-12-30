# Otimização bayesiana

A otimização bayesiana ajusta um modelo substituto a um objetivo caro e escolhe o próximo ponto maximizando uma função de aquisição. A exploração e a explotação são equilibradas por essa escolha, e não por um cronograma fixo.

## O modelo substituto

Um processo gaussiano é o modelo substituto usual. Ele fornece uma média e uma variância a posteriori em cada ponto candidato.

## A aquisição

A melhoria esperada integra a melhoria sobre a distribuição a posteriori. Os limites superiores de confiança combinam média e variância com um único peso.

## O custo de uma rodada

Cada rodada custa uma avaliação do objetivo mais a atualização do modelo substituto. A atualização é barata em relação a um experimento custoso.

Para verificar sua compreensão, ajuste o modelo substituto, maximize a melhoria esperada e conte as avaliações.

A otimização bayesiana gasta avaliações onde o modelo substituto diz que o retorno ou a informação é maior.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com números menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
