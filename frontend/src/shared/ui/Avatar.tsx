interface AvatarProps {
  name: string;
  size?: "small" | "medium" | "large";
  color?: number;
}

const avatarColors = ["sage", "peach", "lavender", "blue", "rose"];

export function Avatar({ name, size = "medium", color }: AvatarProps) {
  const initials =
    name
      .trim()
      .split(/[\s_-]+/)
      .filter(Boolean)
      .map((part) => [...part].find((character) => /\p{L}/u.test(character)))
      .filter((initial): initial is string => Boolean(initial))
      .slice(0, 2)
      .map((initial) => initial.toLocaleUpperCase())
      .join("") || "?";

  return (
    <span
      className={`avatar avatar--${size} avatar--${avatarColors[(color ?? name.length) % avatarColors.length]}`}
    >
      {initials}
    </span>
  );
}
