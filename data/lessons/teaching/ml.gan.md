# Redes Adversárias Generativas

**GAN:** Um gerador $G(z)$ mapeia ruído $z$ para o espaço de dados, enquanto um discriminador $D(x)$ pontua real versus falso; o treinamento é minimax, com $D$ maximizando $\log D(x) + \log(1-D(G(z)))$ e $G$ minimizando o segundo termo. O gradiente do discriminador ensina o gerador.

## Resolvido: uma atualização do discriminador

Tome uma amostra real com $D = 0,9$ e uma falsa com $D = 0,2$:
1. Termo real: $\log 0,9 \approx -0,11$, quase perfeito, pequeno empurrão para elevar $D$ nos dados reais.
2. Termo falso: $\log(1-0,2) = \log 0,8 \approx -0,22$, o falso engana em parte, empurrão para baixar $D$ nos falsos.
3. Objetivo total $\approx -0,33$; ascendê-lo aguça $D$, e a mesma passagem reversa entrega a $G$ gradientes que apontam para falsos mais convincentes.

Assim, as duas redes compartilham uma única passagem reversa: $D$ aprende a discriminar, $G$ aprende pelos olhos de $D$.

## Resolvido: equilíbrio

Tome o treinamento convergido com $G$ igualando exatamente a distribuição dos dados:
1. Amostras reais e falsas são indistinguíveis, então o melhor $D$ produz 0,5 em toda parte.
2. Em $D = 0,5$ o objetivo é $\log 0,5 + \log 0,5 \approx -1,39$, e nenhum dos jogadores pode melhorar sozinho, um equilíbrio de Nash.
3. Na prática, o treinamento paira perto, não exatamente, desse ponto: os gradientes encolhem à medida que $D$ se aproxima do acaso.

Assim, o alvo é preciso: distribuição do gerador igual à dos dados, discriminador no acaso, qualquer desvio de 0,5 diz quem está vencendo.

## Quando o gerador colapsa

Se $G$ descobre que 2 de 10 modos dos dados enganam $D$ de forma confiável, ele pode emitir apenas esses: colapso de modos, com cobertura 0,2 e nenhuma pressão para diversificar. As GANs de Wasserstein substituem a perda do classificador pela distância do transportador de terra (Earth mover) para gradientes mais suaves, mudam o jogo quando os jogadores estagnam.
