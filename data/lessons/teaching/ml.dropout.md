# Regularização por Dropout

**Dropout:** Durante o treinamento, zere cada ativação de forma independente com probabilidade $p$ e reescale as sobreviventes por $1/(1-p)$ (dropout invertido) para manter as esperanças fixas. No momento do teste, o dropout está desligado e todas as unidades permanecem ativas.

## Exemplo resolvido: uma máscara de dropout

Considere uma camada de 100 unidades com $p = 0,5$:
1. Cada unidade sobrevive com probabilidade $1 - p = 0,5$, então cerca de 50 permanecem ativas por passagem direta.
2. Reescale as sobreviventes por $1/(1-0,5) = 2$: uma unidade que produz 3 contribui com 6 quando mantida, 0 quando descartada; a esperança permanece 3 em ambos os casos.
3. No momento do teste, todas as 100 unidades operam sem reescalonamento, fazendo a média das sub-redes vistas no treinamento.

Assim, o dropout invertido mantém as esperanças de treino e teste alinhadas: a rede nunca sofre uma mudança de escala na implantação.

## Exemplo resolvido: contando o conjunto

Considere $n$ unidades com máscaras independentes:
1. Cada unidade está ativa ou inativa: 2 estados por unidade, $2^n$ máscaras possíveis no total.
2. Com $n = 100$, isso dá $2^{100}$ sub-redes compartilhando pesos, muito mais do que se poderia treinar separadamente.
3. Cada passo de treinamento amostra uma máscara e atualiza apenas seus pesos ativos, então toda sub-rede recebe algum treinamento.

Assim, o dropout treina um enorme conjunto com pesos compartilhados de forma barata, e a rede completa no momento do teste aproxima sua média.

## Quando o dropout prejudica

O ruído do dropout ajuda redes grandes, mas deixa as pequenas famintas: uma camada de 10 unidades com $p = 0,5$ mantém 5 unidades e pode nunca formar características estáveis. Use-o onde a capacidade é ampla; omita-o (ou reduza $p$) em camadas minúsculas e, sempre, no momento do teste.
