# Transformers e Atenção

**Atenção:** Para consultas $Q$, chaves $K$, valores $V$, saída $\text{softmax}(QK^T/\sqrt{d_k})V$: pontue cada consulta em relação a cada chave, normalize em pesos, retorne os valores ponderados. A atenção multi-cabeça executa $h$ dessas cabeças em paralelo e as concatena.

## Resolvido: um cálculo de atenção

Considere uma consulta com pontuações $[3, 1, 0]$ em relação a três chaves, valores $[10, 20, 30]$:
1. Exponencie: $e^3 \approx 20,1$, $e^1 \approx 2,7$, $e^0 = 1$; total $\approx 23,8$.
2. Normalize: pesos $\approx [0,84; 0,11; 0,04]$, eles somam 1, gastando a maior parte do peso na melhor correspondência.
3. Misture os valores: $0,84\cdot 10 + 0,11\cdot 20 + 0,04\cdot 30 \approx 11,8$, puxado em direção ao valor de melhor correspondência 10.

Assim, a atenção é uma busca suave: as pontuações de similaridade se tornam pesos de mistura, e a saída é uma média ponderada dos valores.

## Resolvido: dimensões e custo

Considere comprimento de sequência $n = 4$, largura do modelo 512, $h = 8$ cabeças:
1. A matriz de pontuações $QK^T$ é $4\times 4$: cada consulta encontra cada chave, então o custo cresce como $O(n^2)$.
2. Cada cabeça trabalha em $512/8 = 64$ dimensões, a divisão mantém o custo computacional total constante enquanto adiciona subespaços.
3. Sem codificação posicional a operação é equivariante à permutação (reordene as entradas, as saídas se reordenam de forma idêntica), então codificações senoidais devolvem a ordem.

Assim, o poder e o preço do transformer compartilham uma mesma fonte: a comparação entre todos os pares, quadrática no comprimento, sem ordem sem as codificações.

## Quando a atenção é cara demais

Em $n = 100000$ a matriz $n\times n$ é inviável, documentos longos e genomas precisam de alternativas esparsas, lineares ou recorrentes. A máscara causal do decodificador adiciona uma restrição adicional: a geração atende apenas aos tokens passados, permanecendo autorregressiva.
