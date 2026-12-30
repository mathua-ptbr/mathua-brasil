# Amostragem por importância

Nem toda amostra carrega a mesma informação. A amostragem por importância extrai amostras de uma distribuição escolhida e as repondera para que o estimador permaneça não viesado.

## O estimador ponderado

Se uma amostra é extraída com probabilidade q em vez da uniforme p, sua contribuição é ponderada por p sobre q. A média ponderada é não viesada para a esperança original e pode ter variância muito menor.

## Escolha da distribuição

Uma boa proposta concentra mais massa onde o integrando é grande. A proposta ideal é proporcional ao integrando em valor absoluto, o que raramente está disponível, então esquemas práticos usam normas ou magnitudes do gradiente como proxies.

## O trade-off da variância

Pesos desajustados inflam a variância e podem fazer uma única amostra dominar. O tamanho efetivo da amostra mede o dano, e o truncamento ou a mistura com a distribuição uniforme mantém o estimador estável.

Para verificar seu entendimento, pondere por p sobre q, coloque massa nos termos grandes e observe o tamanho efetivo.

A amostragem por importância é a forma geral da ideia de reponderação. Os métodos de redução de variância para gradientes são amostragem por importância sobre o índice da amostra com uma proposta implícita.
