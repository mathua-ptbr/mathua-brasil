# O núcleo do calor

O núcleo do calor é a resposta da equação do calor a uma fonte pontual. Toda solução em toda a reta é uma média ponderada de seus dados iniciais em relação a esse núcleo.

## O núcleo gaussiano

O núcleo é uma densidade normal cuja variância cresce em proporção ao tempo. Ele integra a um para todo tempo positivo, de modo que o calor total é conservado enquanto o perfil se espalha.

## Convolução

A solução é a convolução dos dados iniciais com o núcleo. Cada ponto do perfil inicial contribui com uma gaussiana independente que se alarga à medida que o tempo avança.

## Escala

A largura cresce como a raiz quadrada do tempo e a altura cai como o seu inverso. O produto da altura pela largura permanece constante, o que expressa a conservação da massa.

Para verificar sua compreensão, escreva o núcleo em um dado instante, monte a integral de convolução e acompanhe a largura ao longo do tempo.

O núcleo torna explícita a propriedade de suavização, pois uma convolução com uma gaussiana calcula a média dos dados em uma vizinhança que cresce com o tempo.
