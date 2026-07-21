package clients

import "time"

type Monster struct {
	Index                 string        `json:"index"`
	Name                  string        `json:"name"`
	Size                  string        `json:"size"`
	Type                  string        `json:"type"`
	Alignment             string        `json:"alignment"`
	ArmorClass            []ArmorClass  `json:"armor_class"`
	HitPoints             int           `json:"hit_points"`
	HitDice               string        `json:"hit_dice"`
	HitPointsRoll         string        `json:"hit_points_roll"`
	Speed                 Speed         `json:"speed"`
	Strength              int           `json:"strength"`
	Dexterity             int           `json:"dexterity"`
	Constitution          int           `json:"constitution"`
	Intelligence          int           `json:"intelligence"`
	Wisdom                int           `json:"wisdom"`
	Charisma              int           `json:"charisma"`
	Proficiencies         []Proficiency `json:"proficiencies"`
	DamageVulnerabilities []string      `json:"damage_vulnerabilities"`
	DamageResistances     []string      `json:"damage_resistances"`
	DamageImmunities      []string      `json:"damage_immunities"`
	ConditionImmunities   []Reference   `json:"condition_immunities"`
	Senses                Senses        `json:"senses"`
	Languages             string        `json:"languages"`
	ChallengeRating       float64       `json:"challenge_rating"`
	ProficiencyBonus      int           `json:"proficiency_bonus"`
	XP                    int           `json:"xp"`
	SpecialAbilities      []Ability     `json:"special_abilities"`
	Actions               []Action      `json:"actions"`
	Image                 string        `json:"image"`
	URL                   string        `json:"url"`
	UpdatedAt             time.Time     `json:"updated_at"`
	Forms                 []any         `json:"forms"`
	LegendaryActions      []Action      `json:"legendary_actions"`
	Reactions             []Action      `json:"reactions"`
}

type ArmorClass struct {
	Type  string `json:"type"`
	Value int    `json:"value"`
}

type Speed struct {
	Walk   string `json:"walk,omitempty"`
	Fly    string `json:"fly,omitempty"`
	Swim   string `json:"swim,omitempty"`
	Burrow string `json:"burrow,omitempty"`
	Climb  string `json:"climb,omitempty"`
}

type Proficiency struct {
	Value       int       `json:"value"`
	Proficiency Reference `json:"proficiency"`
}

type Reference struct {
	Index string `json:"index"`
	Name  string `json:"name"`
	URL   string `json:"url"`
}

type Senses struct {
	Darkvision        string `json:"darkvision,omitempty"`
	Blindsight        string `json:"blindsight,omitempty"`
	Tremorsense       string `json:"tremorsense,omitempty"`
	Truesight         string `json:"truesight,omitempty"`
	PassivePerception int    `json:"passive_perception"`
}

type Ability struct {
	Name   string   `json:"name"`
	Desc   string   `json:"desc"`
	Damage []Damage `json:"damage"`
}

type Action struct {
	Name        string   `json:"name"`
	Desc        string   `json:"desc"`
	AttackBonus int      `json:"attack_bonus,omitempty"`
	Damage      []Damage `json:"damage"`
	Actions     []Action `json:"actions,omitempty"`
}

type Damage struct {
	DamageType Reference `json:"damage_type"`
	DamageDice string    `json:"damage_dice"`
}

type Spell struct {
	Index         string        `json:"index"`
	Name          string        `json:"name"`
	Desc          []string      `json:"desc"`
	HigherLevel   []string      `json:"higher_level"`
	Range         string        `json:"range"`
	Components    []string      `json:"components"`
	Material      string        `json:"material,omitempty"`
	Ritual        bool          `json:"ritual"`
	Duration      string        `json:"duration"`
	Concentration bool          `json:"concentration"`
	CastingTime   string        `json:"casting_time"`
	Level         int           `json:"level"`
	Damage        *SpellDamage  `json:"damage,omitempty"`
	DC            *SpellDC      `json:"dc,omitempty"`
	AreaOfEffect  *AreaOfEffect `json:"area_of_effect,omitempty"`
	School        Reference     `json:"school"`
	Classes       []Reference   `json:"classes"`
	Subclasses    []Reference   `json:"subclasses"`
	URL           string        `json:"url"`
	UpdatedAt     time.Time     `json:"updated_at"`
}

type SpellDamage struct {
	DamageType        Reference         `json:"damage_type"`
	DamageAtSlotLevel map[string]string `json:"damage_at_slot_level,omitempty"`
	DamageAtCharLevel map[string]string `json:"damage_at_character_level,omitempty"`
}

type SpellDC struct {
	DCType    Reference `json:"dc_type"`
	DCSuccess string    `json:"dc_success"` // "none", "half", "other"
}

type AreaOfEffect struct {
	Type string `json:"type"` // "sphere", "cone", "cube", "cylinder", "line"
	Size int    `json:"size"`
}
